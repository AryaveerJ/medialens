package core

import (
	"context"
	"testing"

	"github.com/AryaveerJ/medialens/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testModule is a test implementation of AnalysisModule
type testModule struct {
	name        string
	description string
	initialized bool
}

func (m *testModule) Name() string {
	return m.name
}

func (m *testModule) Description() string {
	return m.description
}

func (m *testModule) Initialize(config ModuleConfig) error {
	m.initialized = true
	return nil
}

func (m *testModule) AnalyzeSegment(ctx context.Context, segment *models.Segment) (interface{}, error) {
	return map[string]interface{}{"msq": segment.MSQ}, nil
}

func (m *testModule) AggregateResults(results []interface{}) (interface{}, error) {
	return map[string]interface{}{"count": len(results)}, nil
}

func (m *testModule) GenerateReport(aggregated interface{}) (ModuleReport, error) {
	return ModuleReport{
		ModuleName:    m.name,
		ModuleVersion: "1.0.0",
		Status:        "completed",
		Data:          aggregated,
	}, nil
}

func (m *testModule) Cleanup() error {
	return nil
}

func TestRegisterModule(t *testing.T) {
	// Clear registry for test
	moduleRegistry = make(map[string]func() AnalysisModule)

	RegisterModule("test-module", func() AnalysisModule {
		return &testModule{
			name:        "test-module",
			description: "Test module",
		}
	})

	assert.True(t, IsModuleRegistered("test-module"))
}

func TestGetModule(t *testing.T) {
	// Clear registry for test
	moduleRegistry = make(map[string]func() AnalysisModule)

	RegisterModule("test-module", func() AnalysisModule {
		return &testModule{
			name:        "test-module",
			description: "Test module",
		}
	})

	module, err := GetModule("test-module")
	require.NoError(t, err)
	assert.Equal(t, "test-module", module.Name())
	assert.Equal(t, "Test module", module.Description())
}

func TestGetModule_NotFound(t *testing.T) {
	// Clear registry for test
	moduleRegistry = make(map[string]func() AnalysisModule)

	_, err := GetModule("non-existent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "module not found")
}

func TestListModules(t *testing.T) {
	// Clear registry for test
	moduleRegistry = make(map[string]func() AnalysisModule)

	RegisterModule("module1", func() AnalysisModule {
		return &testModule{name: "module1"}
	})
	RegisterModule("module2", func() AnalysisModule {
		return &testModule{name: "module2"}
	})

	modules := ListModules()
	assert.Len(t, modules, 2)
	assert.Contains(t, modules, "module1")
	assert.Contains(t, modules, "module2")
}

func TestIsModuleRegistered(t *testing.T) {
	// Clear registry for test
	moduleRegistry = make(map[string]func() AnalysisModule)

	RegisterModule("test-module", func() AnalysisModule {
		return &testModule{name: "test-module"}
	})

	assert.True(t, IsModuleRegistered("test-module"))
	assert.False(t, IsModuleRegistered("non-existent"))
}

func TestModuleInterface(t *testing.T) {
	// Ensure testModule implements AnalysisModule
	var _ AnalysisModule = (*testModule)(nil)
}
