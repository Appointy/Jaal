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
