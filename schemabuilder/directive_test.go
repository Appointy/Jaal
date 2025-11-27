package schemabuilder

import (
	"context"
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

type mockDirectiveHandler struct{}

func (m *mockDirectiveHandler) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
	return ctx, nil
}

func (m *mockDirectiveHandler) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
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

	// Type assert to DirectiveDefinition
	def, ok := built.Directives["auth"].(*DirectiveDefinition)
	assert.True(t, ok)
	assert.Equal(t, "auth", def.Name)
}

func TestSchema_Clone_IncludesDirectives(t *testing.T) {
	schema := NewSchema()
	handler := &mockDirectiveHandler{}

	schema.Directive("auth", handler, []DirectiveLocation{DirectiveLocationField})

	cloned := schema.Clone()

	assert.Len(t, cloned.directives, 1)
	assert.Equal(t, "auth", cloned.directives["auth"].Name)
	assert.Equal(t, handler, cloned.directives["auth"].Handler)
}
