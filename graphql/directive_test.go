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
