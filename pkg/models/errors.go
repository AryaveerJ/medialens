package models

import "errors"

var (
	ErrInvalidSegmentURL      = errors.New("segment URL cannot be empty")
	ErrInvalidSegmentDuration = errors.New("segment duration must be positive")
	ErrInvalidVariantID       = errors.New("variant ID cannot be empty")
	ErrInvalidBandwidth       = errors.New("bandwidth must be positive")
	ErrInvalidPlaylistURL      = errors.New("playlist URL cannot be empty")
)
