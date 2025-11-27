# Custom Directives

Jaal supports custom GraphQL directives that can execute logic before and after field resolvers. This feature allows you to implement cross-cutting concerns like authentication, authorization, caching, logging, rate limiting, and result transformation in a reusable, declarative way.

## Table of Contents

- [Overview](#overview)
- [Quick Start](#quick-start)
- [Directive Handler Interface](#directive-handler-interface)
- [Registering Directives](#registering-directives)
- [Attaching Directives to Fields](#attaching-directives-to-fields)
- [Execution Order](#execution-order)
- [Error Handling](#error-handling)
- [Complete Examples](#complete-examples)
- [Best Practices](#best-practices)
- [Advanced Topics](#advanced-topics)

## Overview

Custom directives in Jaal work as middleware around field resolvers. Each directive can:

- **Intercept before resolution**: Validate context, check permissions, or modify the context
- **Intercept after resolution**: Transform results, cache data, or log outcomes
- **Short-circuit execution**: Return errors to prevent resolver execution

Directives follow the GraphQL specification for directive locations and can be applied to various schema elements (fields, objects, arguments, etc.).

## Quick Start

Here's a minimal example of creating and using a custom directive:

```go
package main

import (
    "context"
    "errors"
    "go.appointy.com/jaal/schemabuilder"
)

// 1. Define a directive handler
type AuthDirective struct{}

func (d *AuthDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    userRole := ctx.Value("userRole")
    if userRole == nil {
        return ctx, errors.New("unauthorized: no user in context")
    }

    args := info["args"].(map[string]interface{})
    requiredRole := args["role"].(string)

    if userRole.(string) != requiredRole {
        return ctx, errors.New("unauthorized: insufficient permissions")
    }

    return ctx, nil
}

func (d *AuthDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    return result, nil
}

// 2. Register the directive with the schema
func main() {
    schema := schemabuilder.NewSchema()

    authHandler := &AuthDirective{}
    schema.Directive("auth", authHandler, []schemabuilder.DirectiveLocation{
        schemabuilder.DirectiveLocationField,
    })

    // 3. Define your types and fields
    type User struct {
        Email string
    }

    query := schema.Query()
    query.FieldFunc("user", func() User {
        return User{Email: "admin@example.com"}
    })

    user := schema.Object("User", User{})

    // 4. Attach the directive to a field
    user.FieldFunc("email", func(u User) string {
        return u.Email
    }).Directive("auth", map[string]interface{}{"role": "ADMIN"})

    // 5. Build and use the schema
    builtSchema := schema.MustBuild()
    // ... execute queries
}
```

## Directive Handler Interface

All custom directives must implement the `DirectiveHandler` interface:

```go
type DirectiveHandler interface {
    // BeforeResolve executes before the field resolver
    // Can modify context or return error to short-circuit
    // info contains: "name" (directive name), "args" (directive args), "fieldName" (field name)
    BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error)

    // AfterResolve executes after the field resolver
    // Can transform the result or return error
    // info contains: "name" (directive name), "args" (directive args), "fieldName" (field name)
    AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error)
}
```

### Info Parameter

The `info` parameter is a `map[string]interface{}` containing:

- **`"name"`** (string): The directive name (e.g., "auth", "cache")
- **`"args"`** (map[string]interface{}): The directive arguments passed when attached to a field
- **`"fieldName"`** (string): The name of the field being resolved

Example of accessing info:

```go
func (d *MyDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    directiveName := info["name"].(string)
    fieldName := info["fieldName"].(string)
    args := info["args"].(map[string]interface{})

    if requiredRole, ok := args["role"]; ok {
        // Use the role argument
        _ = requiredRole.(string)
    }

    return ctx, nil
}
```

### Context Modification

`BeforeResolve` can modify the context passed to downstream resolvers:

```go
func (d *UserContextDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    // Add user data to context
    user := fetchUserFromToken(ctx)
    ctx = context.WithValue(ctx, "currentUser", user)
    return ctx, nil
}
```

### Result Transformation

`AfterResolve` can modify the resolver result:

```go
func (d *UppercaseDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    if str, ok := result.(string); ok {
        return strings.ToUpper(str), nil
    }
    return result, nil
}
```

## Registering Directives

Use the `Schema.Directive()` method to register a directive with your schema:

```go
schema := schemabuilder.NewSchema()

handler := &MyDirectiveHandler{}
directive := schema.Directive(
    "myDirective",           // Directive name
    handler,                 // Handler implementation
    []schemabuilder.DirectiveLocation{ // Valid locations
        schemabuilder.DirectiveLocationField,
        schemabuilder.DirectiveLocationObject,
    },
)
```

### Directive Locations

Directive locations specify where a directive can be used according to the GraphQL specification:

```go
const (
    DirectiveLocationQuery              DirectiveLocation = "QUERY"
    DirectiveLocationMutation           DirectiveLocation = "MUTATION"
    DirectiveLocationSubscription       DirectiveLocation = "SUBSCRIPTION"
    DirectiveLocationField              DirectiveLocation = "FIELD"
    DirectiveLocationFragmentDefinition DirectiveLocation = "FRAGMENT_DEFINITION"
    DirectiveLocationFragmentSpread     DirectiveLocation = "FRAGMENT_SPREAD"
    DirectiveLocationInlineFragment     DirectiveLocation = "INLINE_FRAGMENT"
    DirectiveLocationObject             DirectiveLocation = "OBJECT"
    DirectiveLocationFieldDefinition    DirectiveLocation = "FIELD_DEFINITION"
    DirectiveLocationArgumentDefinition DirectiveLocation = "ARGUMENT_DEFINITION"
    DirectiveLocationInterface          DirectiveLocation = "INTERFACE"
    DirectiveLocationUnion              DirectiveLocation = "UNION"
    DirectiveLocationEnum               DirectiveLocation = "ENUM"
    DirectiveLocationEnumValue          DirectiveLocation = "ENUM_VALUE"
    DirectiveLocationInputObject        DirectiveLocation = "INPUT_OBJECT"
    DirectiveLocationInputFieldDef      DirectiveLocation = "INPUT_FIELD_DEFINITION"
)
```

Most commonly, you'll use `DirectiveLocationField` for field-level directives.

## Attaching Directives to Fields

Attach directives to fields using the `.Directive()` method on field definitions:

```go
user := schema.Object("User", User{})

// Simple directive without arguments
user.FieldFunc("name", func(u User) string {
    return u.Name
}).Directive("log", map[string]interface{}{})

// Directive with arguments
user.FieldFunc("email", func(u User) string {
    return u.Email
}).Directive("auth", map[string]interface{}{
    "role": "ADMIN",
    "resource": "user.email",
})

// Multiple directives on the same field (chaining)
user.FieldFunc("creditCard", func(u User) string {
    return u.CreditCard
}).Directive("auth", map[string]interface{}{"role": "ADMIN"}).
   Directive("redact", map[string]interface{}{"pattern": "****"}).
   Directive("log", map[string]interface{}{"level": "audit"})
```

## Execution Order

When multiple directives are attached to a field, they execute in a nested manner:

```go
field.Directive("auth", args).
     Directive("rateLimit", args).
     Directive("log", args)
```

**Execution flow:**

1. `auth.BeforeResolve()` - outermost, executes first
2. `rateLimit.BeforeResolve()`
3. `log.BeforeResolve()`
4. **Field resolver executes**
5. `log.AfterResolve()` - innermost, executes first after resolver
6. `rateLimit.AfterResolve()`
7. `auth.AfterResolve()` - outermost, executes last

This creates a natural "onion" or middleware pattern:

```
auth → rateLimit → log → RESOLVER → log → rateLimit → auth
```

### Practical Example

```go
type LogDirective struct {
    name string
}

func (d *LogDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    fmt.Printf("%s: Before %s\n", d.name, info["fieldName"])
    return ctx, nil
}

func (d *LogDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    fmt.Printf("%s: After %s\n", d.name, info["fieldName"])
    return result, nil
}

// Register two instances
schema.Directive("log1", &LogDirective{name: "log1"}, locations)
schema.Directive("log2", &LogDirective{name: "log2"}, locations)

// Attach both
field.Directive("log1", nil).Directive("log2", nil)

// Output:
// log1: Before fieldName
// log2: Before fieldName
// [resolver executes]
// log2: After fieldName
// log1: After fieldName
```

## Error Handling

Directives can return errors at any point to short-circuit execution:

### BeforeResolve Errors

If `BeforeResolve` returns an error:
- The field resolver **never executes**
- `AfterResolve` for this directive **never executes**
- The error is returned to the client
- Execution stops immediately

```go
func (d *AuthDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    if !isAuthorized(ctx) {
        return ctx, errors.New("unauthorized: insufficient permissions")
        // Resolver will NOT run
        // AfterResolve will NOT run
    }
    return ctx, nil
}
```

### AfterResolve Errors

If `AfterResolve` returns an error:
- The resolver result is **discarded**
- The error is returned to the client

```go
func (d *ValidationDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    if !isValid(result) {
        return nil, errors.New("validation failed: invalid result")
        // Resolver result is discarded
    }
    return result, nil
}
```

### Multiple Directives Error Behavior

When multiple directives are chained:

```go
field.Directive("auth", args).     // Directive 1
     Directive("validate", args)   // Directive 2
```

**If Directive 1's BeforeResolve fails:**
- Directive 2's BeforeResolve never runs
- Resolver never runs
- No AfterResolve methods run

**If resolver succeeds but Directive 2's AfterResolve fails:**
- Directive 1's AfterResolve still runs (it's outer)
- Directive 1 receives the error from Directive 2

## Complete Examples

### Example 1: Authentication Directive

```go
type AuthDirective struct{}

func (d *AuthDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    // Extract required role from directive arguments
    args := info["args"].(map[string]interface{})
    requiredRole, ok := args["role"]
    if !ok {
        return ctx, errors.New("auth directive requires 'role' argument")
    }

    // Get user from context
    user := ctx.Value("currentUser")
    if user == nil {
        return ctx, errors.New("unauthorized: no user in context")
    }

    // Check if user has required role
    userRole := user.(map[string]interface{})["role"]
    if userRole != requiredRole {
        return ctx, fmt.Errorf("unauthorized: requires %s role", requiredRole)
    }

    return ctx, nil
}

func (d *AuthDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    return result, nil
}

// Usage
schema.Directive("auth", &AuthDirective{}, []schemabuilder.DirectiveLocation{
    schemabuilder.DirectiveLocationField,
})

user.FieldFunc("sensitiveData", func(u User) string {
    return u.SensitiveData
}).Directive("auth", map[string]interface{}{"role": "ADMIN"})
```

### Example 2: Caching Directive

```go
type CacheDirective struct {
    cache map[string]interface{}
    mu    sync.RWMutex
}

func NewCacheDirective() *CacheDirective {
    return &CacheDirective{
        cache: make(map[string]interface{}),
    }
}

func (d *CacheDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    // Generate cache key from field name and args
    fieldName := info["fieldName"].(string)
    args := info["args"].(map[string]interface{})
    ttl := 300 // Default TTL
    if t, ok := args["ttl"]; ok {
        ttl = int(t.(float64))
    }

    cacheKey := fmt.Sprintf("%s:%v", fieldName, args)

    d.mu.RLock()
    if cached, ok := d.cache[cacheKey]; ok {
        d.mu.RUnlock()
        // Store cached result in context for AfterResolve to use
        ctx = context.WithValue(ctx, "cacheHit", cached)
        return ctx, nil
    }
    d.mu.RUnlock()

    // Store cache key and TTL for AfterResolve
    ctx = context.WithValue(ctx, "cacheKey", cacheKey)
    ctx = context.WithValue(ctx, "cacheTTL", ttl)

    return ctx, nil
}

func (d *CacheDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    // Check if we had a cache hit
    if cached := ctx.Value("cacheHit"); cached != nil {
        return cached, nil
    }

    // Store new result in cache
    if cacheKey := ctx.Value("cacheKey"); cacheKey != nil {
        d.mu.Lock()
        d.cache[cacheKey.(string)] = result
        d.mu.Unlock()

        // In production, you'd set up TTL-based expiration here
    }

    return result, nil
}

// Usage
cacheDirective := NewCacheDirective()
schema.Directive("cache", cacheDirective, []schemabuilder.DirectiveLocation{
    schemabuilder.DirectiveLocationField,
})

query.FieldFunc("expensiveQuery", func() string {
    time.Sleep(2 * time.Second) // Simulate expensive operation
    return "expensive result"
}).Directive("cache", map[string]interface{}{"ttl": 600})
```

### Example 3: Rate Limiting Directive

```go
type RateLimitDirective struct {
    limits map[string]*rateLimiter
    mu     sync.RWMutex
}

type rateLimiter struct {
    requests []time.Time
    max      int
    window   time.Duration
}

func NewRateLimitDirective() *RateLimitDirective {
    return &RateLimitDirective{
        limits: make(map[string]*rateLimiter),
    }
}

func (d *RateLimitDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    args := info["args"].(map[string]interface{})
    max := int(args["max"].(float64))
    window := time.Duration(args["windowSeconds"].(float64)) * time.Second

    // Get user identifier from context
    userID := ctx.Value("userID")
    if userID == nil {
        return ctx, errors.New("rate limit requires user context")
    }

    key := fmt.Sprintf("%s:%s", userID, info["fieldName"])

    d.mu.Lock()
    defer d.mu.Unlock()

    limiter, exists := d.limits[key]
    if !exists {
        limiter = &rateLimiter{
            requests: make([]time.Time, 0),
            max:      max,
            window:   window,
        }
        d.limits[key] = limiter
    }

    now := time.Now()
    cutoff := now.Add(-window)

    // Remove old requests outside the window
    filtered := make([]time.Time, 0)
    for _, t := range limiter.requests {
        if t.After(cutoff) {
            filtered = append(filtered, t)
        }
    }
    limiter.requests = filtered

    // Check if limit exceeded
    if len(limiter.requests) >= max {
        return ctx, fmt.Errorf("rate limit exceeded: max %d requests per %v", max, window)
    }

    // Record this request
    limiter.requests = append(limiter.requests, now)

    return ctx, nil
}

func (d *RateLimitDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    return result, nil
}

// Usage
schema.Directive("rateLimit", NewRateLimitDirective(), []schemabuilder.DirectiveLocation{
    schemabuilder.DirectiveLocationField,
})

query.FieldFunc("searchUsers", func(args struct{ Query string }) []User {
    return performSearch(args.Query)
}).Directive("rateLimit", map[string]interface{}{
    "max":           100,
    "windowSeconds": 60,
})
```

### Example 4: Logging and Monitoring Directive

```go
type LogDirective struct {
    logger Logger
}

func (d *LogDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    fieldName := info["fieldName"].(string)
    args := info["args"].(map[string]interface{})

    level := "info"
    if l, ok := args["level"]; ok {
        level = l.(string)
    }

    d.logger.Log(level, fmt.Sprintf("Resolving field: %s", fieldName))

    // Store start time for duration calculation
    ctx = context.WithValue(ctx, "startTime", time.Now())

    return ctx, nil
}

func (d *LogDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    fieldName := info["fieldName"].(string)

    // Calculate duration
    startTime := ctx.Value("startTime").(time.Time)
    duration := time.Since(startTime)

    d.logger.Log("info", fmt.Sprintf("Resolved field: %s in %v", fieldName, duration))

    // Log result size for debugging
    resultJSON, _ := json.Marshal(result)
    d.logger.Log("debug", fmt.Sprintf("Result size: %d bytes", len(resultJSON)))

    return result, nil
}

// Usage
schema.Directive("log", &LogDirective{logger: myLogger}, []schemabuilder.DirectiveLocation{
    schemabuilder.DirectiveLocationField,
})

user.FieldFunc("profile", func(u User) Profile {
    return fetchProfile(u)
}).Directive("log", map[string]interface{}{"level": "debug"})
```

## Best Practices

### 1. Keep Directives Focused

Each directive should have a single, clear responsibility:

```go
// Good: Focused directives
field.Directive("auth", authArgs).
     Directive("cache", cacheArgs).
     Directive("log", logArgs)

// Bad: One directive doing too much
field.Directive("authCacheLog", allArgs)
```

### 2. Use Context for State Passing

Pass data from `BeforeResolve` to `AfterResolve` via context:

```go
func (d *MyDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    ctx = context.WithValue(ctx, "startTime", time.Now())
    return ctx, nil
}

func (d *MyDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    startTime := ctx.Value("startTime").(time.Time)
    duration := time.Since(startTime)
    // Use duration...
    return result, nil
}
```

### 3. Handle Missing Arguments Gracefully

Always validate directive arguments:

```go
func (d *AuthDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    args := info["args"].(map[string]interface{})

    role, ok := args["role"]
    if !ok {
        return ctx, errors.New("auth directive requires 'role' argument")
    }

    // Continue with role...
    return ctx, nil
}
```

### 4. Consider Thread Safety

If your directive maintains state, ensure it's thread-safe:

```go
type CacheDirective struct {
    cache map[string]interface{}
    mu    sync.RWMutex  // Protect shared state
}
```

### 5. Provide Clear Error Messages

Include context in error messages:

```go
return ctx, fmt.Errorf("auth directive on field '%s': user lacks required role '%s'",
    info["fieldName"], requiredRole)
```

### 6. Document Directive Arguments

Clearly document what arguments your directives expect:

```go
// AuthDirective implements authentication checks on fields
//
// Arguments:
//   - role (string, required): The required user role (e.g., "ADMIN", "USER")
//   - resource (string, optional): The resource being accessed for fine-grained control
//
// Context Requirements:
//   - "currentUser": Must contain user object with "role" field
//
// Example:
//   field.Directive("auth", map[string]interface{}{
//       "role": "ADMIN",
//       "resource": "users.email",
//   })
type AuthDirective struct{}
```

### 7. Test Directives in Isolation

Write unit tests for directive logic:

```go
func TestAuthDirective_BeforeResolve_Success(t *testing.T) {
    directive := &AuthDirective{}

    ctx := context.WithValue(context.Background(), "currentUser", map[string]interface{}{
        "role": "ADMIN",
    })

    info := map[string]interface{}{
        "args": map[string]interface{}{"role": "ADMIN"},
        "fieldName": "testField",
    }

    newCtx, err := directive.BeforeResolve(ctx, info)

    assert.NoError(t, err)
    assert.NotNil(t, newCtx)
}
```

## Advanced Topics

### Composing Directives

Create higher-order directives by composing simpler ones:

```go
type CompositeDirective struct {
    directives []DirectiveHandler
}

func (c *CompositeDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    var err error
    for _, directive := range c.directives {
        ctx, err = directive.BeforeResolve(ctx, info)
        if err != nil {
            return ctx, err
        }
    }
    return ctx, nil
}

func (c *CompositeDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    var err error
    // Execute in reverse order
    for i := len(c.directives) - 1; i >= 0; i-- {
        result, err = c.directives[i].AfterResolve(ctx, info, result)
        if err != nil {
            return nil, err
        }
    }
    return result, nil
}
```

### Conditional Execution

Implement directives that conditionally execute based on context:

```go
type ConditionalDirective struct {
    condition func(ctx context.Context) bool
    handler   DirectiveHandler
}

func (d *ConditionalDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    if d.condition(ctx) {
        return d.handler.BeforeResolve(ctx, info)
    }
    return ctx, nil
}
```

### Schema Cloning with Directives

When cloning schemas, directives are automatically included:

```go
originalSchema := schemabuilder.NewSchema()
originalSchema.Directive("auth", authHandler, locations)

clonedSchema := originalSchema.Clone()
// clonedSchema includes the "auth" directive
```

### Accessing Field Type Information

While the basic `info` parameter provides field name, you can enhance directives to access more metadata by storing it during registration.

### Performance Considerations

1. **Minimize work in BeforeResolve**: This runs on every field resolution
2. **Use caching wisely**: Cache directive results when appropriate
3. **Avoid expensive operations**: Defer expensive work to AfterResolve when possible
4. **Profile directive overhead**: Measure impact on query execution time

### Integration with Middleware

Directives complement GraphQL middleware and can be used together:

```go
// Global middleware for all requests
server.Use(authMiddleware)

// Field-specific directives for granular control
field.Directive("requireAdmin", adminArgs)
```

### Error Recovery

Implement graceful degradation when directives fail:

```go
func (d *CacheDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    cached, err := d.getFromCache(key)
    if err != nil {
        // Log error but don't fail - let resolver run
        log.Printf("Cache error: %v", err)
        return ctx, nil
    }

    if cached != nil {
        ctx = context.WithValue(ctx, "cacheHit", cached)
    }
    return ctx, nil
}
```

## Summary

Custom directives in Jaal provide a powerful way to add cross-cutting concerns to your GraphQL API:

1. **Define**: Implement the `DirectiveHandler` interface
2. **Register**: Call `schema.Directive()` to register with the schema
3. **Attach**: Use `.Directive()` on fields to apply directives
4. **Execute**: Directives run automatically before and after resolvers

Directives enable clean separation of concerns, making your GraphQL API more maintainable and your business logic more focused.

For more examples, see the test files:
- `/graphql/directive_integration_test.go` - End-to-end examples
- `/graphql/directive_execution_test.go` - Execution behavior tests
- `/schemabuilder/directive_test.go` - Registration tests
