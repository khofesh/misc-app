package main

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/khofesh/misc-app/internal/img2text"
)

func TestRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"response":"new"}`))
	}))
	defer srv.Close()

	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		files     []string
		existing  string
		overwrite bool
		want      map[string]string
		wantErr   bool
	}{
		{"converts", []string{"a.png", "b.PNG", "n.md"}, "", false,
			map[string]string{"a.txt": "new\n", "b.txt": "new\n"}, false},
		{"same base name", []string{"a.jpg", "a.png"}, "", false,
			map[string]string{"a.txt": "new\n", "a.png.txt": "new\n"}, false},
		{"skips existing", []string{"a.png"}, "a.txt", false, map[string]string{"a.txt": "old"}, false},
		{"overwrites", []string{"a.png"}, "a.txt", true, map[string]string{"a.txt": "new\n"}, false},
		{"no images", []string{"n.md"}, "", false, nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in, out := t.TempDir(), t.TempDir()
			for _, f := range tc.files {
				if err := os.WriteFile(filepath.Join(in, f), img.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.existing != "" {
				if err := os.WriteFile(filepath.Join(out, tc.existing), []byte("old"), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			c := &img2text.Client{Host: srv.URL, Model: "m"}
			err := run(context.Background(), c, in, out, tc.overwrite)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			entries, err := os.ReadDir(out)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != len(tc.want) {
				t.Fatalf("got %d outputs, want %d", len(entries), len(tc.want))
			}
			for f, want := range tc.want {
				got, err := os.ReadFile(filepath.Join(out, f))
				if err != nil || string(got) != want {
					t.Fatalf("%s = %q, %v; want %q", f, got, err, want)
				}
			}
		})
	}
}
