package reporter

import "github.com/AryaveerJ/medialens/pkg/models"

// Reporter defines the interface for report generators
type Reporter interface {
	Generate(report *models.Report) ([]byte, error)
	Write(report *models.Report, path string) error
}
