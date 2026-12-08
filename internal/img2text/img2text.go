// Package img2text transcribes text in images with an Ollama vision model.
package img2text

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif" // register decoders
	_ "image/jpeg"
	"image/png"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/khofesh/misc-app/internal/exif"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const prompt = "Transcribe all text in this image exactly as written, line by line, " +
	"in reading order. Do not translate, correct, or explain. Output only the text."

type Client struct {
	Host  string
	Model string
	HTTP  *http.Client
}

// IsImage reports whether name has a supported image extension.
func IsImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tif", ".tiff", ".webp":
		return true
	}
	return false
}

// normalize returns data as an upright JPEG or PNG, which Ollama accepts.
func normalize(data []byte) ([]byte, error) {
	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	o := 1
	if format == "jpeg" {
		o = exif.Orientation(data)
	}
	if o == 1 && (format == "jpeg" || format == "png") {
		return data, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, exif.Apply(img, o)); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	return buf.Bytes(), nil
}

// Extract returns the text found in the image data.
func (c *Client) Extract(ctx context.Context, data []byte) (string, error) {
	img, err := normalize(data)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(map[string]any{
		"model":   c.Model,
		"prompt":  prompt,
		"images":  [][]byte{img},
		"stream":  false,
		"options": map[string]any{"temperature": 0, "num_ctx": 8192},
	})
	if err != nil {
		return "", fmt.Errorf("encode request: %w", err)
	}

	url := strings.TrimSuffix(c.Host, "/") + "/api/generate"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	res, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("call ollama: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		return "", fmt.Errorf("ollama: %s: %s", res.Status, bytes.TrimSpace(msg))
	}
	var out struct {
		Response   string `json:"response"`
		DoneReason string `json:"done_reason"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if out.DoneReason == "length" {
		return "", fmt.Errorf("ollama: output truncated")
	}
	return strings.TrimSpace(out.Response), nil
}
