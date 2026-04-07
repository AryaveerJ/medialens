package hls

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/AryaveerJ/medialens/pkg/logger"
	"github.com/AryaveerJ/medialens/pkg/models"
	"github.com/grafov/m3u8"
	"go.uber.org/zap"
)

// ParseMedia parses an HLS media playlist
func (p *HLSParser) ParseMedia(playlistURL string) (*models.MediaPlaylist, error) {
	logger.Debug("fetching media playlist", zap.String("url", playlistURL))

	resp, err := http.Get(playlistURL)
	if err != nil {
		logger.Error("failed to fetch media playlist", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch media playlist: %w", err)
	}
	defer resp.Body.Close()

	logger.Debug("decoding media playlist", zap.String("url", playlistURL))
	playlist, _, err := m3u8.DecodeFrom(resp.Body, false)
	if err != nil {
		logger.Error("failed to decode media playlist", zap.Error(err))
		return nil, fmt.Errorf("failed to decode media playlist: %w", err)
	}

	mediaPlaylist, ok := playlist.(*m3u8.MediaPlaylist)
	if !ok {
		logger.Error("not a media playlist", zap.String("url", playlistURL))
		return nil, fmt.Errorf("not a media playlist")
	}

	logger.Info("media playlist parsed",
		zap.String("url", playlistURL),
		zap.Int("segments", len(mediaPlaylist.Segments)),
		zap.Uint64("start_msq", mediaPlaylist.SeqNo),
	)

	result := &models.MediaPlaylist{
		URL:      playlistURL,
		Duration: mediaPlaylist.TargetDuration,
		Segments: make([]models.Segment, 0),
	}

	baseURL, err := url.Parse(playlistURL)
	if err != nil {
		return nil, fmt.Errorf("invalid playlist URL: %w", err)
	}

	// Get the starting MSQ
	startMSQ := mediaPlaylist.SeqNo

	for i, seg := range mediaPlaylist.Segments {
		if seg == nil {
			continue
		}

		segmentURL := resolveURL(baseURL, seg.URI)

		result.Segments = append(result.Segments, models.Segment{
			MSQ:      startMSQ + uint64(i),
			URL:      segmentURL,
			Duration: seg.Duration,
		})
	}

	return result, nil
}
