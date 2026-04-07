package downloader

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDownloader(t *testing.T) {
	downloader := NewDownloader()
	assert.NotNil(t, downloader)
	assert.Equal(t, 3, downloader.maxRetries)
	assert.Equal(t, 30*time.Second, downloader.client.Timeout)
}

func TestDownloader_DownloadToTemp(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("test segment data"))
	}))
	defer server.Close()

	downloader := NewDownloader()
	filePath, err := downloader.DownloadToTemp(server.URL)
	require.NoError(t, err)
	defer os.Remove(filePath)

	data, err := os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Equal(t, "test segment data", string(data))
}

func TestDownloader_Retry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Write([]byte("success"))
	}))
	defer server.Close()

	downloader := NewDownloader()
	downloader.SetMaxRetries(3)
	filePath, err := downloader.DownloadToTemp(server.URL)
	require.NoError(t, err)
	defer os.Remove(filePath)

	assert.Equal(t, 2, attempts)
}

func TestDownloader_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.Write([]byte("too slow"))
	}))
	defer server.Close()

	downloader := NewDownloader()
	downloader.SetTimeout(100 * time.Millisecond)
	_, err := downloader.DownloadToTemp(server.URL)
	assert.Error(t, err)
}
