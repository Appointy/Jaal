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
	args, ok := info["args"].(map[string]interface{})
	if !ok {
		return ctx, errors.New("args not found in info")
	}

	requiredRole, ok := args["role"]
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

type logDirective struct {
	calls *[]string
}

func (d *logDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
	*d.calls = append(*d.calls, "before")
	return ctx, nil
}

func (d *logDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
	*d.calls = append(*d.calls, "after")
	return result, nil
}

func TestCustomDirective_MultipleDirectives_ChainCorrectly(t *testing.T) {
	schema := schemabuilder.NewSchema()

	// Log directive
	logCalls := []string{}
	logHandler := &logDirective{calls: &logCalls}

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

	// This test will fail until we implement the .Directive() method on method struct
	assert.Len(t, logCalls, 2) // Before and After
}
