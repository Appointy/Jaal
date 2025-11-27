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
