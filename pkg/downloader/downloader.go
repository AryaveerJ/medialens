package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/AryaveerJ/medialens/pkg/logger"
	"go.uber.org/zap"
)

// Downloader handles downloading segments
type Downloader struct {
	client      *http.Client
	maxRetries  int
	retryDelay  time.Duration
	tempDir     string
}

// NewDownloader creates a new downloader
func NewDownloader() *Downloader {
	return &Downloader{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		maxRetries: 3,
		retryDelay: 1 * time.Second,
		tempDir:    os.TempDir(),
	}
}

// SetTimeout sets the HTTP client timeout
func (d *Downloader) SetTimeout(timeout time.Duration) {
	d.client.Timeout = timeout
}

// SetMaxRetries sets the maximum number of retries
func (d *Downloader) SetMaxRetries(maxRetries int) {
	d.maxRetries = maxRetries
}

// DownloadToTemp downloads a segment to a temporary file
func (d *Downloader) DownloadToTemp(url string) (string, error) {
	var lastErr error

	for attempt := 0; attempt <= d.maxRetries; attempt++ {
		if attempt > 0 {
			logger.Debug("retrying download",
				zap.String("url", url),
				zap.Int("attempt", attempt),
			)
			time.Sleep(d.retryDelay * time.Duration(attempt))
		}

		filePath, err := d.download(url)
		if err == nil {
			logger.Debug("segment downloaded successfully",
				zap.String("url", url),
				zap.String("temp_file", filePath),
			)
			return filePath, nil
		}

		lastErr = err
		logger.Debug("download attempt failed",
			zap.String("url", url),
			zap.Int("attempt", attempt),
			zap.Error(err),
		)
	}

	logger.Error("download failed after retries",
		zap.String("url", url),
		zap.Int("max_retries", d.maxRetries),
		zap.Error(lastErr),
	)
	return "", fmt.Errorf("failed after %d retries: %w", d.maxRetries, lastErr)
}

func (d *Downloader) download(url string) (string, error) {
	resp, err := d.client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp(d.tempDir, "medialens-segment-*.ts")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}

	_, err = io.Copy(tmpFile, resp.Body)
	tmpFile.Close()

	if err != nil {
		os.Remove(tmpFile.Name())
		return "", fmt.Errorf("failed to write temp file: %w", err)
	}

	return tmpFile.Name(), nil
}
