package img2text

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/gif"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testImage(t *testing.T, enc func(*bytes.Buffer, image.Image) error) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := enc(&b, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestExtract(t *testing.T) {
	pngData := testImage(t, func(b *bytes.Buffer, m image.Image) error { return png.Encode(b, m) })
	gifData := testImage(t, func(b *bytes.Buffer, m image.Image) error { return gif.Encode(b, m, nil) })

	tests := []struct {
		name    string
		data    []byte
		status  int
		reply   string
		want    string
		wantErr bool
	}{
		{"png", pngData, 200, `{"response":" hello\n","done_reason":"stop"}`, "hello", false},
		{"gif converted", gifData, 200, `{"response":"x"}`, "x", false},
		{"not an image", []byte("nope"), 200, `{}`, "", true},
		{"server error", pngData, 404, `{"error":"model not found"}`, "", true},
		{"truncated", pngData, 200, `{"response":"a","done_reason":"length"}`, "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct{ Images [][]byte }
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Images) != 1 {
					t.Errorf("bad request: %v", err)
				} else if _, err := png.Decode(bytes.NewReader(req.Images[0])); err != nil {
					t.Errorf("image not png: %v", err)
				}
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.reply))
			}))
			defer srv.Close()

			c := &Client{Host: srv.URL, Model: "m"}
			got, err := c.Extract(context.Background(), tc.data)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Fatalf("got %q, %v; want %q, err %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestIsImage(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"a.JPG", true},
		{"a.webp", true},
		{"a.txt", false},
		{"jpg", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsImage(tc.name); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
