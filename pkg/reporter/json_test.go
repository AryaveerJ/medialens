package reporter

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/AryaveerJ/medialens/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSONReporter_Generate(t *testing.T) {
	reporter := NewJSONReporter(false)

	report := &models.Report{
		AnalysisMetadata: models.AnalysisMetadata{
			ToolName:          "medialens",
			ToolVersion:       "1.0.0",
			AnalysisTimestamp: time.Now(),
		},
	}

	data, err := reporter.Generate(report)
	require.NoError(t, err)

	var unmarshaled models.Report
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, "medialens", unmarshaled.AnalysisMetadata.ToolName)
}

func TestJSONReporter_Generate_PrettyPrint(t *testing.T) {
	reporter := NewJSONReporter(true)

	report := &models.Report{
		AnalysisMetadata: models.AnalysisMetadata{
			ToolName: "medialens",
		},
	}

	data, err := reporter.Generate(report)
	require.NoError(t, err)

	// Pretty print should include newlines
	assert.Contains(t, string(data), "\n")
}
