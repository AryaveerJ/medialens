package parser

import "github.com/AryaveerJ/medialens/pkg/models"

// Parser defines the interface for playlist parsers
type Parser interface {
	// ParseMaster parses a master playlist and returns variants
	ParseMaster(url string) (*models.MasterPlaylist, error)

	// ParseMedia parses a media playlist and returns segments
	ParseMedia(url string) (*models.MediaPlaylist, error)
}
