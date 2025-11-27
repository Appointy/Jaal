# Custom Directives Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add support for custom GraphQL directives (like @auth, @cache) with before/after resolver hooks

**Architecture:** Three-layer system: (1) Registration in schemabuilder, (2) Validation during Build(), (3) Execution as middleware in execute.go

**Tech Stack:** Go, Jaal GraphQL library, existing test infrastructure (testify/assert)

---

## Task 1: Add DirectiveLocation Type

**Files:**
- Create: `schemabuilder/directive.go`
- Test: `schemabuilder/directive_test.go`

**Step 1: Write the failing test**

Create `schemabuilder/directive_test.go`:

```go
package schemabuilder

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDirectiveLocation_String(t *testing.T) {
	assert.Equal(t, "FIELD", string(DirectiveLocationField))
	assert.Equal(t, "OBJECT", string(DirectiveLocationObject))
	assert.Equal(t, "ARGUMENT_DEFINITION", string(DirectiveLocationArgumentDefinition))
	assert.Equal(t, "QUERY", string(DirectiveLocationQuery))
	assert.Equal(t, "MUTATION", string(DirectiveLocationMutation))
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./schemabuilder -v -run TestDirectiveLocation_String`
Expected: FAIL with "undefined: DirectiveLocationField"

**Step 3: Write minimal implementation**

Create `schemabuilder/directive.go`:

```go
package schemabuilder

import "context"

// DirectiveLocation specifies where a directive can be used per GraphQL spec
type DirectiveLocation string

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

// DirectiveInfo contains context passed to directive handlers during execution
type DirectiveInfo struct {
	Name       string
	Args       map[string]interface{}
	FieldName  string
	ObjectType string
}

// DirectiveHandler is the interface that custom directives must implement
type DirectiveHandler interface {
	// BeforeResolve executes before the field resolver
	// Can modify context or return error to short-circuit
	BeforeResolve(ctx context.Context, info DirectiveInfo) (context.Context, error)

	// AfterResolve executes after the field resolver
	// Can transform the result or return error
	AfterResolve(ctx context.Context, info DirectiveInfo, result interface{}) (interface{}, error)
}

// DirectiveDefinition holds a registered directive's metadata and handler
type DirectiveDefinition struct {
	Name      string
	Locations []DirectiveLocation
	Handler   DirectiveHandler
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./schemabuilder -v -run TestDirectiveLocation_String`
Expected: PASS

**Step 5: Commit**

```bash
git add schemabuilder/directive.go schemabuilder/directive_test.go
git commit -m "feat: add DirectiveLocation type and DirectiveHandler interface"
```

---

## Task 2: Add Schema.Directive() Registration Method

**Files:**
- Modify: `schemabuilder/schema.go`
- Modify: `schemabuilder/directive_test.go`

**Step 1: Write the failing test**

Add to `schemabuilder/directive_test.go`:

```go
type mockDirectiveHandler struct{}

func (m *mockDirectiveHandler) BeforeResolve(ctx context.Context, info DirectiveInfo) (context.Context, error) {
	return ctx, nil
}

func (m *mockDirectiveHandler) AfterResolve(ctx context.Context, info DirectiveInfo, result interface{}) (interface{}, error) {
	return result, nil
}

func TestSchema_Directive(t *testing.T) {
	schema := NewSchema()
	handler := &mockDirectiveHandler{}

	def := schema.Directive("auth", handler, []DirectiveLocation{DirectiveLocationField})

	assert.NotNil(t, def)
	assert.Equal(t, "auth", def.Name)
	assert.Equal(t, handler, def.Handler)
	assert.Equal(t, []DirectiveLocation{DirectiveLocationField}, def.Locations)
}

func TestSchema_Directive_StoresInMap(t *testing.T) {
	schema := NewSchema()
	handler := &mockDirectiveHandler{}

	schema.Directive("auth", handler, []DirectiveLocation{DirectiveLocationField})

	// Should be accessible via schema.directives
	assert.Len(t, schema.directives, 1)
	assert.NotNil(t, schema.directives["auth"])
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./schemabuilder -v -run TestSchema_Directive`
Expected: FAIL with "schema.Directive undefined"

**Step 3: Write minimal implementation**

In `schemabuilder/schema.go`, update the Schema struct:

```go
type Schema struct {
	objects      map[string]*Object
	enumTypes    map[reflect.Type]*EnumMapping
	inputObjects map[string]*InputObject
	directives   map[string]*DirectiveDefinition // ADD THIS LINE
}
```

Add the method after the existing methods in `schema.go`:

```go
// Directive registers a custom directive with the schema
func (s *Schema) Directive(name string, handler DirectiveHandler, locations []DirectiveLocation) *DirectiveDefinition {
	if s.directives == nil {
		s.directives = make(map[string]*DirectiveDefinition)
	}

	def := &DirectiveDefinition{
		Name:      name,
		Handler:   handler,
		Locations: locations,
	}
	s.directives[name] = def
	return def
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./schemabuilder -v -run TestSchema_Directive`
Expected: PASS

**Step 5: Commit**

```bash
git add schemabuilder/schema.go schemabuilder/directive_test.go
git commit -m "feat: add Schema.Directive() registration method"
```

---

## Task 3: Add RuntimeDirective to graphql Package

**Files:**
- Modify: `graphql/types.go` (around line 150 where Field is defined)
- Create: `graphql/directive_test.go`

**Step 1: Write the failing test**

Create `graphql/directive_test.go`:

```go
package graphql

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRuntimeDirective_Creation(t *testing.T) {
	rd := &RuntimeDirective{
		Name: "auth",
		Args: map[string]interface{}{"role": "ADMIN"},
	}

	assert.Equal(t, "auth", rd.Name)
	assert.Equal(t, "ADMIN", rd.Args["role"])
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./graphql -v -run TestRuntimeDirective_Creation`
Expected: FAIL with "undefined: RuntimeDirective"

**Step 3: Write minimal implementation**

In `graphql/types.go`, add after the Directive struct (around line 232):

```go
// RuntimeDirective represents a directive instance attached to a field with its handler
type RuntimeDirective struct {
	Name    string
	Args    map[string]interface{}
	Handler interface{} // DirectiveHandler interface (to avoid circular import)
}
```

Update the Field struct (around line 150) to include:

```go
type Field struct {
	Resolve         FieldFunc
	Type            Type
	Args            map[string]Argument
	ParseArguments  ArgumentParser
	Expensive       bool
	External        bool
	LazyExecution   bool
	LazyResolver    LazyResolverFunc
	Directives      []*RuntimeDirective // ADD THIS LINE
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./graphql -v -run TestRuntimeDirective_Creation`
Expected: PASS

**Step 5: Commit**

```bash
git add graphql/types.go graphql/directive_test.go
git commit -m "feat: add RuntimeDirective type and Field.Directives"
```

---

## Task 4: Pass Directives from Schema to Built Schema

**Files:**
- Modify: `schemabuilder/schema.go` (Build method around line 165)
- Modify: `graphql/types.go` (Schema struct around line 240)
- Modify: `schemabuilder/directive_test.go`

**Step 1: Write the failing test**

Add to `schemabuilder/directive_test.go`:

```go
func TestSchema_Build_PassesDirectives(t *testing.T) {
	schema := NewSchema()
	handler := &mockDirectiveHandler{}

	schema.Directive("auth", handler, []DirectiveLocation{DirectiveLocationField})

	query := schema.Query()
	query.FieldFunc("test", func() string { return "hello" })

	built, err := schema.Build()
	assert.NoError(t, err)
	assert.NotNil(t, built.Directives)
	assert.Len(t, built.Directives, 1)
	assert.Equal(t, "auth", built.Directives["auth"].Name)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./schemabuilder -v -run TestSchema_Build_PassesDirectives`
Expected: FAIL with "built.Directives undefined"

**Step 3: Write minimal implementation**

In `graphql/types.go`, update the Schema struct (around line 240):

```go
type Schema struct {
	Query        Type
	Mutation     Type
	Subscription Type
	Directives   map[string]interface{} // ADD THIS LINE - use interface{} to avoid circular import
}
```

In `schemabuilder/schema.go`, update the Build method (around line 212):

```go
func (s *Schema) Build() (*graphql.Schema, error) {
	sb := &schemaBuilder{
		types:        make(map[reflect.Type]graphql.Type),
		objects:      make(map[reflect.Type]*Object),
		enumMappings: s.enumTypes,
		typeCache:    make(map[reflect.Type]cachedType, 0),
		inputObjects: make(map[reflect.Type]*InputObject, 0),
	}

	for _, object := range s.objects {
		typ := reflect.TypeOf(object.Type)
		if typ.Kind() != reflect.Struct {
			return nil, fmt.Errorf("object.Type should be a struct, not %s", typ.String())
		}

		if _, ok := sb.objects[typ]; ok {
			return nil, fmt.Errorf("duplicate object for %s", typ.String())
		}

		sb.objects[typ] = object
	}

	for _, inputObject := range s.inputObjects {
		typ := reflect.TypeOf(inputObject.Type)
		if typ.Kind() != reflect.Struct {
			return nil, fmt.Errorf("inputObject.Type should be a struct, not %s", typ.String())
		}

		if _, ok := sb.inputObjects[typ]; ok {
			return nil, fmt.Errorf("duplicate inputObject for %s", typ.String())
		}

		sb.inputObjects[typ] = inputObject
	}

	queryTyp, err := sb.getType(reflect.TypeOf(&query{}))
	if err != nil {
		return nil, err
	}
	mutationTyp, err := sb.getType(reflect.TypeOf(&mutation{}))
	if err != nil {
		return nil, err
	}
	subscriptionTyp, err := sb.getType(reflect.TypeOf(&Subscription{}))
	if err != nil {
		return nil, err
	}

	// Convert directives to interface{} map to avoid circular import
	directives := make(map[string]interface{})
	for name, def := range s.directives {
		directives[name] = def
	}

	return &graphql.Schema{
		Query:        queryTyp,
		Mutation:     mutationTyp,
		Subscription: subscriptionTyp,
		Directives:   directives, // ADD THIS LINE
	}, nil
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./schemabuilder -v -run TestSchema_Build_PassesDirectives`
Expected: PASS

**Step 5: Commit**

```bash
git add schemabuilder/schema.go graphql/types.go schemabuilder/directive_test.go
git commit -m "feat: pass directives from schema to built schema"
```

---

## Task 5: Add Directive Execution Helper Functions

**Files:**
- Modify: `graphql/execute.go`
- Create: `graphql/directive_execution_test.go`

**Step 1: Write the failing test**

Create `graphql/directive_execution_test.go`:

```go
package graphql

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

type testDirectiveHandler struct {
	beforeCalled bool
	afterCalled  bool
	beforeErr    error
	afterErr     error
	afterResult  interface{}
}

func (h *testDirectiveHandler) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
	h.beforeCalled = true
	return ctx, h.beforeErr
}

func (h *testDirectiveHandler) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
	h.afterCalled = true
	if h.afterErr != nil {
		return nil, h.afterErr
	}
	if h.afterResult != nil {
		return h.afterResult, nil
	}
	return result, nil
}

func TestExecuteBeforeDirectives_NoDirectives(t *testing.T) {
	e := &Executor{}
	field := &Field{Directives: nil}
	selection := &Selection{Name: "test"}

	ctx, err := e.executeBeforeDirectives(context.Background(), field, selection)

	assert.NoError(t, err)
	assert.NotNil(t, ctx)
}

func TestExecuteBeforeDirectives_CallsHandler(t *testing.T) {
	handler := &testDirectiveHandler{}
	e := &Executor{}
	field := &Field{
		Directives: []*RuntimeDirective{
			{Name: "test", Args: map[string]interface{}{}, Handler: handler},
		},
	}
	selection := &Selection{Name: "testField"}

	ctx, err := e.executeBeforeDirectives(context.Background(), field, selection)

	assert.NoError(t, err)
	assert.True(t, handler.beforeCalled)
	assert.NotNil(t, ctx)
}

func TestExecuteBeforeDirectives_ReturnsError(t *testing.T) {
	handler := &testDirectiveHandler{beforeErr: errors.New("auth failed")}
	e := &Executor{}
	field := &Field{
		Directives: []*RuntimeDirective{
			{Name: "auth", Args: map[string]interface{}{}, Handler: handler},
		},
	}
	selection := &Selection{Name: "testField"}

	ctx, err := e.executeBeforeDirectives(context.Background(), field, selection)

	assert.Error(t, err)
	assert.Equal(t, "auth failed", err.Error())
	assert.NotNil(t, ctx)
}

func TestExecuteAfterDirectives_NoDirectives(t *testing.T) {
	e := &Executor{}
	field := &Field{Directives: nil}
	selection := &Selection{Name: "test"}

	result, err := e.executeAfterDirectives(context.Background(), field, selection, "original")

	assert.NoError(t, err)
	assert.Equal(t, "original", result)
}

func TestExecuteAfterDirectives_CallsHandler(t *testing.T) {
	handler := &testDirectiveHandler{}
	e := &Executor{}
	field := &Field{
		Directives: []*RuntimeDirective{
			{Name: "test", Args: map[string]interface{}{}, Handler: handler},
		},
	}
	selection := &Selection{Name: "testField"}

	result, err := e.executeAfterDirectives(context.Background(), field, selection, "original")

	assert.NoError(t, err)
	assert.True(t, handler.afterCalled)
	assert.Equal(t, "original", result)
}

func TestExecuteAfterDirectives_TransformsResult(t *testing.T) {
	handler := &testDirectiveHandler{afterResult: "transformed"}
	e := &Executor{}
	field := &Field{
		Directives: []*RuntimeDirective{
			{Name: "transform", Args: map[string]interface{}{}, Handler: handler},
		},
	}
	selection := &Selection{Name: "testField"}

	result, err := e.executeAfterDirectives(context.Background(), field, selection, "original")

	assert.NoError(t, err)
	assert.Equal(t, "transformed", result)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./graphql -v -run TestExecuteBeforeDirectives`
Expected: FAIL with "e.executeBeforeDirectives undefined"

**Step 3: Write minimal implementation**

In `graphql/execute.go`, add these methods after the `shouldIncludeNode` function (around line 341):

```go
// executeBeforeDirectives runs BeforeResolve for all directives on a field
func (e *Executor) executeBeforeDirectives(ctx context.Context, field *Field, selection *Selection) (context.Context, error) {
	if field.Directives == nil || len(field.Directives) == 0 {
		return ctx, nil
	}

	for _, directive := range field.Directives {
		if directive.Handler == nil {
			continue
		}

		// Type assert to the handler interface
		type beforeHandler interface {
			BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error)
		}

		handler, ok := directive.Handler.(beforeHandler)
		if !ok {
			continue
		}

		info := map[string]interface{}{
			"name": directive.Name,
			"args": directive.Args,
			"fieldName": selection.Name,
		}

		var err error
		ctx, err = handler.BeforeResolve(ctx, info)
		if err != nil {
			return ctx, err
		}
	}

	return ctx, nil
}

// executeAfterDirectives runs AfterResolve for all directives on a field (in reverse order)
func (e *Executor) executeAfterDirectives(ctx context.Context, field *Field, selection *Selection, result interface{}) (interface{}, error) {
	if field.Directives == nil || len(field.Directives) == 0 {
		return result, nil
	}

	// Execute in reverse order
	for i := len(field.Directives) - 1; i >= 0; i-- {
		directive := field.Directives[i]
		if directive.Handler == nil {
			continue
		}

		// Type assert to the handler interface
		type afterHandler interface {
			AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error)
		}

		handler, ok := directive.Handler.(afterHandler)
		if !ok {
			continue
		}

		info := map[string]interface{}{
			"name": directive.Name,
			"args": directive.Args,
			"fieldName": selection.Name,
		}

		var err error
		result, err = handler.AfterResolve(ctx, info, result)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./graphql -v -run TestExecuteBeforeDirectives`
Run: `go test ./graphql -v -run TestExecuteAfterDirectives`
Expected: ALL PASS

**Step 5: Commit**

```bash
git add graphql/execute.go graphql/directive_execution_test.go
git commit -m "feat: add directive execution helper functions"
```

---

## Task 6: Integrate Directive Execution into resolveAndExecute

**Files:**
- Modify: `graphql/execute.go` (resolveAndExecute method around line 182)
- Modify: `graphql/directive_execution_test.go`

**Step 1: Write the failing test**

Add to `graphql/directive_execution_test.go`:

```go
func TestResolveAndExecute_WithDirectives(t *testing.T) {
	handler := &testDirectiveHandler{}
	field := &Field{
		Resolve: func(ctx context.Context, source, args interface{}, selectionSet *SelectionSet) (interface{}, error) {
			return "resolved", nil
		},
		Type: &Scalar{Type: "string"},
		ParseArguments: func(json interface{}) (interface{}, error) {
			return nil, nil
		},
		Directives: []*RuntimeDirective{
			{Name: "test", Args: map[string]interface{}{}, Handler: handler},
		},
	}

	selection := &Selection{
		Name:  "testField",
		Alias: "testField",
		Args:  nil,
		SelectionSet: nil,
	}

	e := &Executor{}
	result, err := e.resolveAndExecute(context.Background(), field, nil, selection)

	assert.NoError(t, err)
	assert.True(t, handler.beforeCalled, "BeforeResolve should be called")
	assert.True(t, handler.afterCalled, "AfterResolve should be called")
	assert.Equal(t, "resolved", result)
}

func TestResolveAndExecute_DirectiveError_SkipsResolver(t *testing.T) {
	resolverCalled := false
	handler := &testDirectiveHandler{beforeErr: errors.New("unauthorized")}

	field := &Field{
		Resolve: func(ctx context.Context, source, args interface{}, selectionSet *SelectionSet) (interface{}, error) {
			resolverCalled = true
			return "resolved", nil
		},
		Type: &Scalar{Type: "string"},
		ParseArguments: func(json interface{}) (interface{}, error) {
			return nil, nil
		},
		Directives: []*RuntimeDirective{
			{Name: "auth", Args: map[string]interface{}{}, Handler: handler},
		},
	}

	selection := &Selection{
		Name:  "testField",
		Alias: "testField",
		Args:  nil,
		SelectionSet: nil,
	}

	e := &Executor{}
	result, err := e.resolveAndExecute(context.Background(), field, nil, selection)

	assert.Error(t, err)
	assert.Equal(t, "unauthorized", err.Error())
	assert.False(t, resolverCalled, "Resolver should not be called when directive fails")
	assert.Nil(t, result)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./graphql -v -run TestResolveAndExecute_WithDirectives`
Expected: FAIL with assertions failing (directives not called)

**Step 3: Write minimal implementation**

In `graphql/execute.go`, update the `resolveAndExecute` method (around line 182):

```go
func (e *Executor) resolveAndExecute(ctx context.Context, field *Field, source interface{}, selection *Selection) (interface{}, error) {
	// Execute BeforeResolve directives
	var err error
	ctx, err = e.executeBeforeDirectives(ctx, field, selection)
	if err != nil {
		return nil, err
	}

	value, err := safeExecuteResolver(ctx, field, source, selection.Args, selection.SelectionSet)
	if err != nil {
		return nil, err
	}

	// If a field returns function, then do not execute the function at the moment
	if field.LazyExecution {
		e.iterate = true
		return &computationOutput{
			Function:  value,
			Field:     field,
			Selection: selection,
		}, nil
	}

	// Execute type resolution
	resolved, err := e.execute(ctx, field.Type, value, selection.SelectionSet)
	if err != nil {
		return nil, err
	}

	// Execute AfterResolve directives
	resolved, err = e.executeAfterDirectives(ctx, field, selection, resolved)
	if err != nil {
		return nil, err
	}

	return resolved, nil
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./graphql -v -run TestResolveAndExecute_WithDirectives`
Expected: PASS

**Step 5: Commit**

```bash
git add graphql/execute.go graphql/directive_execution_test.go
git commit -m "feat: integrate directive execution into resolveAndExecute"
```

---

## Task 7: Add End-to-End Integration Test

**Files:**
- Create: `graphql/directive_integration_test.go`

**Step 1: Write the failing test**

Create `graphql/directive_integration_test.go`:

```go
package graphql_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.appointy.com/jaal/graphql"
	"go.appointy.com/jaal/schemabuilder"
)

type authDirective struct {
	allowedRole string
}

func (d *authDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
	// Get required role from directive args
	requiredRole, ok := info["args"].(map[string]interface{})["role"]
	if !ok {
		return ctx, errors.New("role argument required")
	}

	// Get user role from context
	userRole := ctx.Value("userRole")
	if userRole == nil {
		return ctx, errors.New("unauthorized: no user in context")
	}

	if userRole.(string) != requiredRole.(string) {
		return ctx, errors.New("unauthorized: insufficient permissions")
	}

	return ctx, nil
}

func (d *authDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
	return result, nil
}

func TestCustomDirective_Auth_Success(t *testing.T) {
	schema := schemabuilder.NewSchema()

	// Register auth directive
	authHandler := &authDirective{}
	schema.Directive("auth", authHandler, []schemabuilder.DirectiveLocation{schemabuilder.DirectiveLocationField})

	// Create simple query
	query := schema.Query()
	query.FieldFunc("publicField", func() string {
		return "public data"
	})

	type User struct {
		Email string
	}

	query.FieldFunc("user", func() User {
		return User{Email: "admin@example.com"}
	})

	user := schema.Object("User", User{})
	emailField := user.FieldFunc("email", func(u User) string {
		return u.Email
	})

	// Attach @auth directive to email field
	// NOTE: This is the registration API we need to implement
	emailField.Directive("auth", map[string]interface{}{"role": "ADMIN"})

	builtSchema := schema.MustBuild()

	// Query public field - should work without auth
	q1, _ := graphql.Parse(`{ publicField }`, nil)
	e := graphql.Executor{}
	result, err := e.Execute(context.Background(), builtSchema.Query, nil, q1)
	assert.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"publicField": "public data"}, result)

	// Query protected field with ADMIN role - should succeed
	q2, _ := graphql.Parse(`{ user { email } }`, nil)
	ctx := context.WithValue(context.Background(), "userRole", "ADMIN")
	result, err = e.Execute(ctx, builtSchema.Query, nil, q2)
	assert.NoError(t, err)
	expected := map[string]interface{}{
		"user": map[string]interface{}{
			"email": "admin@example.com",
		},
	}
	assert.Equal(t, expected, result)

	// Query protected field with USER role - should fail
	ctx2 := context.WithValue(context.Background(), "userRole", "USER")
	result, err = e.Execute(ctx2, builtSchema.Query, nil, q2)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized: insufficient permissions")
}

func TestCustomDirective_MultipleDirectives_ChainCorrectly(t *testing.T) {
	schema := schemabuilder.NewSchema()

	// Log directive
	logCalls := []string{}
	logHandler := &struct{
		calls *[]string
	}{&logCalls}

	// Use anonymous struct to implement interface
	schema.Directive("log", logHandler, []schemabuilder.DirectiveLocation{schemabuilder.DirectiveLocationField})

	query := schema.Query()
	testField := query.FieldFunc("test", func() string {
		return "result"
	})

	// Chain directives
	testField.Directive("log", map[string]interface{}{})

	builtSchema := schema.MustBuild()
	q, _ := graphql.Parse(`{ test }`, nil)
	e := graphql.Executor{}
	_, _ = e.Execute(context.Background(), builtSchema.Query, nil, q)

	// This test will fail until we implement the .Directive() method on FieldFuncResult
	assert.Len(t, logCalls, 2) // Before and After
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./graphql -v -run TestCustomDirective_Auth_Success`
Expected: FAIL with "emailField.Directive undefined" (method doesn't exist yet)

**Step 3: Add .Directive() method to FieldFuncResult**

This requires understanding the schemabuilder Object structure. In `schemabuilder/output.go`, find the `FieldFuncResult` type and add:

First, check what exists:

```bash
grep -n "type FieldFuncResult" schemabuilder/*.go
```

Then add the Directive method to the appropriate type. This will likely be in `schemabuilder/output.go` or `schemabuilder/function.go`.

Add this method:

```go
// Directive attaches a directive to this field
func (f *FieldFuncResult) Directive(name string, args map[string]interface{}) *FieldFuncResult {
	if f.field.Directives == nil {
		f.field.Directives = make(map[string]map[string]interface{})
	}
	f.field.Directives[name] = args
	return f
}
```

And update the `field` struct in schemabuilder to track directives:

```go
type field struct {
	Fn                interface{}
	MarkedNonNullable bool
	Directives        map[string]map[string]interface{} // ADD THIS
}
```

**Step 4: Connect directives during schema build**

In `schemabuilder/build.go`, in the `buildFunction` or similar method that creates `graphql.Field` instances, add logic to:

1. Look up directive definitions from schema.directives
2. Create RuntimeDirective instances
3. Attach to field.Directives

This requires modifying the schemaBuilder to have access to the schema's directive definitions.

Add to `schemaBuilder` struct in `build.go`:

```go
type schemaBuilder struct {
	types        map[reflect.Type]graphql.Type
	objects      map[reflect.Type]*Object
	enumMappings map[reflect.Type]*EnumMapping
	typeCache    map[reflect.Type]cachedType
	inputObjects map[reflect.Type]*InputObject
	directives   map[string]*DirectiveDefinition // ADD THIS
}
```

Update Schema.Build() to pass directives:

```go
func (s *Schema) Build() (*graphql.Schema, error) {
	sb := &schemaBuilder{
		types:        make(map[reflect.Type]graphql.Type),
		objects:      make(map[reflect.Type]*Object),
		enumMappings: s.enumTypes,
		typeCache:    make(map[reflect.Type]cachedType, 0),
		inputObjects: make(map[reflect.Type]*InputObject, 0),
		directives:   s.directives, // ADD THIS
	}
	// ... rest of build logic
}
```

In the function that builds fields (likely in `schemabuilder/build.go`), add:

```go
// When building a Field from a method/field definition
if methodDef.Directives != nil {
	runtimeDirectives := make([]*graphql.RuntimeDirective, 0, len(methodDef.Directives))
	for directiveName, args := range methodDef.Directives {
		if def, ok := sb.directives[directiveName]; ok {
			runtimeDirectives = append(runtimeDirectives, &graphql.RuntimeDirective{
				Name:    directiveName,
				Args:    args,
				Handler: def.Handler,
			})
		} else {
			return nil, fmt.Errorf("undefined directive: %s", directiveName)
		}
	}
	field.Directives = runtimeDirectives
}
```

**Step 5: Run test to verify it passes**

Run: `go test ./graphql -v -run TestCustomDirective_Auth_Success`
Expected: PASS

**Step 6: Commit**

```bash
git add graphql/directive_integration_test.go schemabuilder/output.go schemabuilder/build.go
git commit -m "feat: add end-to-end custom directive integration test"
```

---

## Task 8: Update Clone Method to Include Directives

**Files:**
- Modify: `schemabuilder/schema.go` (Clone method around line 229)
- Modify: `schemabuilder/directive_test.go`

**Step 1: Write the failing test**

Add to `schemabuilder/directive_test.go`:

```go
func TestSchema_Clone_IncludesDirectives(t *testing.T) {
	schema := NewSchema()
	handler := &mockDirectiveHandler{}

	schema.Directive("auth", handler, []DirectiveLocation{DirectiveLocationField})

	cloned := schema.Clone()

	assert.Len(t, cloned.directives, 1)
	assert.Equal(t, "auth", cloned.directives["auth"].Name)
	assert.Equal(t, handler, cloned.directives["auth"].Handler)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./schemabuilder -v -run TestSchema_Clone_IncludesDirectives`
Expected: FAIL (directives not cloned)

**Step 3: Write minimal implementation**

In `schemabuilder/schema.go`, update the `Clone()` method (around line 229):

```go
func (s *Schema) Clone() *Schema {
	copy := Schema{
		objects:      make(map[string]*Object, len(s.objects)),
		inputObjects: make(map[string]*InputObject, len(s.inputObjects)),
		enumTypes:    make(map[reflect.Type]*EnumMapping, len(s.enumTypes)),
		directives:   make(map[string]*DirectiveDefinition, len(s.directives)), // ADD THIS
	}

	for key, value := range s.objects {
		copy.objects[key] = copyObject(value)
	}

	for key, value := range s.inputObjects {
		copy.inputObjects[key] = copyInputObject(value)
	}

	for key, value := range s.enumTypes {
		copy.enumTypes[key] = copyEnumMappings(value)
	}

	// ADD THIS BLOCK
	for key, value := range s.directives {
		copy.directives[key] = &DirectiveDefinition{
			Name:      value.Name,
			Locations: value.Locations,
			Handler:   value.Handler,
		}
	}

	return &copy
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./schemabuilder -v -run TestSchema_Clone_IncludesDirectives`
Expected: PASS

**Step 5: Commit**

```bash
git add schemabuilder/schema.go schemabuilder/directive_test.go
git commit -m "feat: update Clone method to include directives"
```

---

## Task 9: Run All Tests and Verify

**Step 1: Run all tests**

Run: `go test ./... -v`
Expected: All tests PASS

**Step 2: If any tests fail, fix them**

Address any failing tests by:
1. Reading the error message
2. Identifying the root cause
3. Fixing the code
4. Re-running tests

**Step 3: Run tests with race detector**

Run: `go test ./... -race`
Expected: PASS with no race conditions

**Step 4: Commit if any fixes were made**

```bash
git add .
git commit -m "fix: address test failures and race conditions"
```

---

## Task 10: Add Documentation

**Files:**
- Create: `docs/custom-directives.md`

**Step 1: Write documentation**

Create `docs/custom-directives.md`:

```markdown
# Custom Directives

Jaal supports custom GraphQL directives that can execute logic before and after field resolvers.

## Defining a Directive Handler

Implement the `DirectiveHandler` interface:

\`\`\`go
type AuthDirective struct {
    // your state
}

func (d *AuthDirective) BeforeResolve(ctx context.Context, info DirectiveInfo) (context.Context, error) {
    // Runs before field resolver
    // Can modify context or return error to short-circuit
    return ctx, nil
}

func (d *AuthDirective) AfterResolve(ctx context.Context, info DirectiveInfo, result interface{}) (interface{}, error) {
    // Runs after field resolver
    // Can transform result or return error
    return result, nil
}
\`\`\`

## Registering a Directive

\`\`\`go
schema := schemabuilder.NewSchema()
authHandler := &AuthDirective{}
schema.Directive("auth", authHandler, []schemabuilder.DirectiveLocation{
    schemabuilder.DirectiveLocationField,
})
\`\`\`

## Using Directives on Fields

\`\`\`go
user := schema.Object("User", User{})
user.FieldFunc("email", func(u User) string {
    return u.Email
}).Directive("auth", map[string]interface{}{"role": "ADMIN"})
\`\`\`

## Execution Order

Multiple directives chain naturally:

\`\`\`graphql
field @auth(role: "ADMIN") @rateLimit(max: 100) @log
\`\`\`

Execution: `@auth` → `@rateLimit` → `@log` → resolver → `@log` → `@rateLimit` → `@auth`

## Error Handling

- `BeforeResolve()` error → field returns error, resolver never runs
- `AfterResolve()` error → field returns error, resolver result discarded
\`\`\`

**Step 2: Commit documentation**

```bash
git add docs/custom-directives.md
git commit -m "docs: add custom directives documentation"
```

---

## Validation Checklist

Before considering this feature complete:

- [ ] All tests pass (`go test ./...`)
- [ ] No race conditions (`go test ./... -race`)
- [ ] Can register directives on schema
- [ ] Can attach directives to fields
- [ ] BeforeResolve executes before resolver
- [ ] AfterResolve executes after resolver
- [ ] Directive errors short-circuit execution
- [ ] Multiple directives chain correctly
- [ ] Documentation is complete
- [ ] Integration test demonstrates real-world usage

---

## Notes for Implementation

**TDD Reminder:** Write the test, watch it fail, implement minimal code, watch it pass, commit.

**YAGNI:** Don't add argument type validation, argument definitions, or introspection support yet. Those can be separate features.

**DRY:** Reuse existing error handling patterns (jerrors.NestErrorPaths).

**Circular Import Handling:** Use `interface{}` in graphql package to reference DirectiveHandler from schemabuilder to avoid circular imports.

**Integration Points:**
1. Registration: schemabuilder.Schema.Directive()
2. Attachment: FieldFuncResult.Directive()
3. Build: schemaBuilder converts to RuntimeDirective
4. Execution: execute.go runs before/after hooks
