package reporter

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/AryaveerJ/medialens/pkg/models"
)

// JSONReporter generates JSON reports
type JSONReporter struct {
	prettyPrint bool
}

// NewJSONReporter creates a new JSON reporter
func NewJSONReporter(prettyPrint bool) *JSONReporter {
	return &JSONReporter{
		prettyPrint: prettyPrint,
	}
}

// Generate generates JSON bytes from a report
func (r *JSONReporter) Generate(report *models.Report) ([]byte, error) {
	if r.prettyPrint {
		return json.MarshalIndent(report, "", "  ")
	}
	return json.Marshal(report)
}

// Write writes a report to a file
func (r *JSONReporter) Write(report *models.Report, path string) error {
	data, err := r.Generate(report)
	if err != nil {
		return fmt.Errorf("failed to generate JSON: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}
