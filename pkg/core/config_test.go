package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestModuleConfig(t *testing.T) {
	config := ModuleConfig{
		Enabled:     true,
		WorkerCount: 16,
		Options: map[string]interface{}{
			"key": "value",
		},
	}

	assert.True(t, config.Enabled)
	assert.Equal(t, 16, config.WorkerCount)
	assert.Equal(t, "value", config.Options["key"])
}
