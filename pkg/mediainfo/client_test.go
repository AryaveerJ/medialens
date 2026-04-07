package mediainfo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	client := NewClient("")
	assert.Equal(t, "mediainfo", client.binaryPath)
	assert.Equal(t, 10*time.Second, client.timeout)

	client2 := NewClient("/usr/bin/mediainfo")
	assert.Equal(t, "/usr/bin/mediainfo", client2.binaryPath)
}

func TestSetTimeout(t *testing.T) {
	client := NewClient("")
	client.SetTimeout(5 * time.Second)
	assert.Equal(t, 5*time.Second, client.timeout)
}

func TestResult_HasClosedCaptions(t *testing.T) {
	tests := []struct {
		name     string
		fixture  string
		expected bool
	}{
		{
			name:     "with captions",
			fixture:  "sample_with_cc.json",
			expected: true,
		},
		{
			name:     "without captions",
			fixture:  "sample_without_cc.json",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Get the project root (go up from pkg/mediainfo to project root)
			wd, err := os.Getwd()
			require.NoError(t, err)
			projectRoot := filepath.Join(wd, "..", "..")
			fixturePath := filepath.Join(projectRoot, "test", "fixtures", "mediainfo", tt.fixture)
			data, err := os.ReadFile(fixturePath)
			require.NoError(t, err)

			var result Result
			err = json.Unmarshal(data, &result)
			require.NoError(t, err)

			assert.Equal(t, tt.expected, result.HasClosedCaptions())
		})
	}
}

func TestResult_GetCaptionInfo(t *testing.T) {
	wd, err := os.Getwd()
	require.NoError(t, err)
	projectRoot := filepath.Join(wd, "..", "..")
	fixturePath := filepath.Join(projectRoot, "test", "fixtures", "mediainfo", "sample_with_cc.json")
	data, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	var result Result
	err = json.Unmarshal(data, &result)
	require.NoError(t, err)

	captions := result.GetCaptionInfo()
	require.Len(t, captions, 1)

	assert.Equal(t, "EIA-608", captions[0].Format)
	assert.Equal(t, "SCTE 128 / DTVCC Transport", captions[0].MuxingMode)
	assert.Equal(t, "eng", captions[0].Language)
}

func TestResult_GetCaptionInfo_NoCaptions(t *testing.T) {
	wd, err := os.Getwd()
	require.NoError(t, err)
	projectRoot := filepath.Join(wd, "..", "..")
	fixturePath := filepath.Join(projectRoot, "test", "fixtures", "mediainfo", "sample_without_cc.json")
	data, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	var result Result
	err = json.Unmarshal(data, &result)
	require.NoError(t, err)

	captions := result.GetCaptionInfo()
	assert.Len(t, captions, 0)
}

func TestResult_GetCaptionInfo_CEA708(t *testing.T) {
	jsonData := `{
		"media": {
			"track": [
				{
					"@type": "Text",
					"Format": "CEA-708",
					"MuxingMode": "DTVCC Transport",
					"Language": "eng"
				}
			]
		}
	}`

	var result Result
	err := json.Unmarshal([]byte(jsonData), &result)
	require.NoError(t, err)

	captions := result.GetCaptionInfo()
	require.Len(t, captions, 1)
	assert.Equal(t, "CEA-708", captions[0].Format)
}

func TestResult_GetCaptionInfo_DTVCC(t *testing.T) {
	jsonData := `{
		"media": {
			"track": [
				{
					"@type": "Other",
					"Format": "DTVCC",
					"MuxingMode": "SCTE 128",
					"Language": "eng"
				}
			]
		}
	}`

	var result Result
	err := json.Unmarshal([]byte(jsonData), &result)
	require.NoError(t, err)

	captions := result.GetCaptionInfo()
	require.Len(t, captions, 1)
	assert.Equal(t, "DTVCC", captions[0].Format)
}
