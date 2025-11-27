# Custom Directives Design

**Date:** 2025-11-27
**Priority:** Medium
**Components:** `schemabuilder`, `graphql/execute`

## Overview

This design adds support for custom GraphQL directives in Jaal, allowing developers to define directives like `@auth(role: ADMIN)` that execute logic before and after field resolvers.

## Current State

Jaal currently hardcodes only `@skip` and `@include` directives in `graphql/execute.go:310-341`:

```go
func shouldIncludeNode(directives []*Directive) (bool, error) {
   // Only checks "skip" and "include" manually.
   // Ignores all other directives.
}
```

All other directives are **ignored** during execution.

## User Story

As a backend developer, I need to define custom directives (e.g., `@auth(role: ADMIN)`) in my schema and have them execute logic before and after the field resolver.

## Architecture

### Three-Layer Architecture

1. **Registration Layer** (`schemabuilder`): Developers register directive definitions with handlers
2. **Build Layer** (`schemabuilder/build.go`): Directives are validated and attached to schema elements
3. **Execution Layer** (`graphql/execute.go`): Directives execute as middleware before/after field resolution

### Core Components

```go
// DirectiveHandler interface - implemented by directive authors
type DirectiveHandler interface {
    BeforeResolve(ctx context.Context, info DirectiveInfo) (context.Context, error)
    AfterResolve(ctx context.Context, info DirectiveInfo, result interface{}) (interface{}, error)
}

// DirectiveInfo - passed to handlers
type DirectiveInfo struct {
    Name       string
    Args       map[string]interface{}
    FieldName  string
    ObjectType string
    Variables  map[string]interface{}
}

// DirectiveDefinition - registered in schema
type DirectiveDefinition struct {
    Name      string
    Locations []DirectiveLocation // FIELD, OBJECT, ARGUMENT, etc.
    Args      map[string]ArgumentDefinition
    Handler   DirectiveHandler
}
```

### Registration API

```go
schema := schemabuilder.NewSchema()
schema.Directive("auth", authDirective, []DirectiveLocation{FIELD, OBJECT})
```

## Execution Flow

### Directive Execution Pipeline

When resolving a field:

```
1. Check @skip/@include (existing behavior)
2. Execute BeforeResolve() for each directive (in order)
   - Can modify context
   - Can short-circuit (return error to skip resolver)
3. Execute field resolver (existing behavior)
4. Execute AfterResolve() for each directive (in reverse order)
   - Can transform/wrap result
   - Can return error
5. Return final result
```

### Modified `resolveAndExecute()` in execute.go

```go
func (e *Executor) resolveAndExecute(ctx context.Context, field *Field, source interface{}, selection *Selection) (interface{}, error) {
    // Execute BeforeResolve directives
    ctx, err := e.executeBeforeDirectives(ctx, field, selection)
    if err != nil {
        return nil, err
    }

    // Execute resolver (existing code)
    value, err := safeExecuteResolver(ctx, field, source, selection.Args, selection.SelectionSet)
    if err != nil {
        return nil, err
    }

    // Execute AfterResolve directives
    value, err = e.executeAfterDirectives(ctx, field, selection, value)
    if err != nil {
        return nil, err
    }

    // Continue with type execution (existing code)
    if field.LazyExecution {
        // ... existing lazy execution logic
    }

    return e.execute(ctx, field.Type, value, selection.SelectionSet)
}
```

### Directive Chaining

Multiple directives chain naturally:
```graphql
field @auth(role: "ADMIN") @rateLimit(max: 100) @log
```

Execution order: `@auth` → `@rateLimit` → `@log` → resolver → `@log` → `@rateLimit` → `@auth`

## Data Structures

### Changes to `schemabuilder/schema.go`

```go
type Schema struct {
    objects      map[string]*Object
    enumTypes    map[reflect.Type]*EnumMapping
    inputObjects map[string]*InputObject
    directives   map[string]*DirectiveDefinition  // NEW
}

// New method to register directives
func (s *Schema) Directive(name string, handler DirectiveHandler, locations []DirectiveLocation) *DirectiveDefinition {
    if s.directives == nil {
        s.directives = make(map[string]*DirectiveDefinition)
    }

    def := &DirectiveDefinition{
        Name:      name,
        Handler:   handler,
        Locations: locations,
        Args:      make(map[string]ArgumentDefinition),
    }
    s.directives[name] = def
    return def
}
```

### Changes to `graphql/types.go`

```go
// Enhanced Field type to carry directive handlers
type Field struct {
    // ... existing fields
    Directives []*RuntimeDirective  // NEW - directive instances with handlers
}

// Runtime directive instance (different from parsed Directive)
type RuntimeDirective struct {
    Definition *DirectiveDefinition
    Args       map[string]interface{}
}
```

### Changes to `graphql.Schema` (built schema)

```go
type Schema struct {
    Query        Type
    Mutation     Type
    Subscription Type
    Directives   map[string]*DirectiveDefinition  // NEW
}
```

## Build Phase Validation

During `schema.Build()`, validate:
- Directive locations match usage (e.g., FIELD directive on field)
- Required directive arguments are provided
- Argument types match directive definition
- No undefined directives used

## Error Handling

### Build-time Errors (Schema Validation)

- Undefined directive used → panic with clear message
- Wrong directive location → panic
- Invalid argument types → panic

### Runtime Errors (Execution)

- `BeforeResolve()` error → field returns error (resolver never runs)
- `AfterResolve()` error → field returns error (discards resolver result)
- Errors propagate via existing `jerrors.NestErrorPaths()`

## Example Usage

### Auth Directive

```go
type AuthDirective struct{}

func (d *AuthDirective) BeforeResolve(ctx context.Context, info DirectiveInfo) (context.Context, error) {
    requiredRole := info.Args["role"].(string)

    // Get user from context
    user := ctx.Value("user")
    if user == nil {
        return nil, errors.New("unauthorized: no user in context")
    }

    // Check role
    if !user.HasRole(requiredRole) {
        return nil, fmt.Errorf("unauthorized: requires role %s", requiredRole)
    }

    return ctx, nil
}

func (d *AuthDirective) AfterResolve(ctx context.Context, info DirectiveInfo, result interface{}) (interface{}, error) {
    // No post-processing needed for auth
    return result, nil
}

// Registration
schema := schemabuilder.NewSchema()
authDir := schema.Directive("auth", &AuthDirective{}, []DirectiveLocation{FIELD})
authDir.Arg("role", "String!")

// Usage in schema
user := schema.Object("User", User{})
user.FieldFunc("email", func(u *User) string {
    return u.Email
}).Directive("auth", map[string]interface{}{"role": "ADMIN"})
```

### Cache Directive

```go
type CacheDirective struct {
    cache Cache
}

func (d *CacheDirective) BeforeResolve(ctx context.Context, info DirectiveInfo) (context.Context, error) {
    ttl := info.Args["ttl"].(int)
    key := fmt.Sprintf("%s:%s", info.ObjectType, info.FieldName)

    if cached, ok := d.cache.Get(key); ok {
        // Store cached value in context to skip resolver
        return context.WithValue(ctx, "cached", cached), nil
    }

    return context.WithValue(ctx, "cacheTTL", ttl), ctx, nil
}

func (d *CacheDirective) AfterResolve(ctx context.Context, info DirectiveInfo, result interface{}) (interface{}, error) {
    // Check if we used cache
    if ctx.Value("cached") != nil {
        return ctx.Value("cached"), nil
    }

    // Store in cache
    ttl := ctx.Value("cacheTTL").(int)
    key := fmt.Sprintf("%s:%s", info.ObjectType, info.FieldName)
    d.cache.Set(key, result, time.Duration(ttl)*time.Second)

    return result, nil
}
```

## Implementation Files to Modify

1. **schemabuilder/schema.go** - Add `Directive()` method and `directives` map
2. **schemabuilder/types.go** - Add `DirectiveHandler`, `DirectiveDefinition`, `DirectiveInfo` types
3. **schemabuilder/build.go** - Validate directives during build phase
4. **graphql/types.go** - Add `RuntimeDirective` and update `Field` struct
5. **graphql/execute.go** - Add `executeBeforeDirectives()` and `executeAfterDirectives()` methods
6. **introspection/introspection.go** - Update to expose custom directives in introspection

## GraphQL Spec Compliance

This design follows the GraphQL specification for directives:
- **Locations**: FIELD, OBJECT, ARGUMENT, QUERY, MUTATION (per spec)
- **Execution Timing**: Directives execute during query execution (not build time)
- **Composition**: Multiple directives on same element execute in order
- **Built-in Directives**: `@skip` and `@include` remain unchanged

## Next Steps

After design approval:
1. Create isolated git worktree for implementation
2. Write detailed implementation plan with bite-sized tasks
3. Implement using test-driven development
4. Add comprehensive tests for directive registration, validation, and execution
