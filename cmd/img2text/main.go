package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/khofesh/misc-app/internal/img2text"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	var in, out string
	flag.StringVar(&in, "input", "", "input folder of images (required)")
	flag.StringVar(&in, "i", "", "shorthand for -input")
	flag.StringVar(&out, "output", filepath.Join("output", "img2text"), "output folder")
	flag.StringVar(&out, "o", filepath.Join("output", "img2text"), "shorthand for -output")
	model := flag.String("model", "qwen2.5vl:7b", "ollama vision model")
	host := flag.String("host", defaultHost(), "ollama server URL")
	overwrite := flag.Bool("overwrite", false, "overwrite existing output files")
	flag.Parse()

	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	if in == "" {
		flag.Usage()
		os.Exit(1)
	}

	c := &img2text.Client{Host: *host, Model: *model}
	if err := run(context.Background(), c, in, out, *overwrite); err != nil {
		log.Error().Err(err).Msg("failed")
		os.Exit(1)
	}
}

func defaultHost() string {
	h := os.Getenv("OLLAMA_HOST")
	if h == "" {
		return "http://localhost:11434"
	}
	if !strings.Contains(h, "://") {
		h = "http://" + h
	}
	return h
}

func run(ctx context.Context, c *img2text.Client, in, out string, overwrite bool) error {
	entries, err := os.ReadDir(in)
	if err != nil {
		return fmt.Errorf("read input folder: %w", err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return fmt.Errorf("create output folder: %w", err)
	}

	var found, failed int
	seen := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !img2text.IsImage(name) {
			continue
		}
		found++

		base := strings.TrimSuffix(name, filepath.Ext(name))
		if seen[base] {
			base = name
		}
		seen[base] = true
		dst := filepath.Join(out, base+".txt")

		if !overwrite {
			if _, err := os.Stat(dst); err == nil {
				log.Warn().Str("file", dst).Msg("output exists, skipping (use -overwrite)")
				continue
			}
		}

		start := time.Now()
		if err := convert(ctx, c, filepath.Join(in, name), dst); err != nil {
			failed++
			log.Error().Err(err).Str("file", name).Msg("failed")
			continue
		}
		log.Info().Str("file", name).Str("output", dst).Dur("elapsed", time.Since(start)).Msg("converted")
	}

	if found == 0 {
		return errors.New("no images in input folder")
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d images failed", failed, found)
	}
	return nil
}

func convert(ctx context.Context, c *img2text.Client, src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	text, err := c.Extract(ctx, data)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, []byte(text+"\n"), 0o644)
}
