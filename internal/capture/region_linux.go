package capture

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
)

// SelectRegion asks Plasma to capture only the pixels the user confirms.
// Keep both the PNG and any partial writes out of the clipboard and Pictures.
func SelectRegion(ctx context.Context) (image.Image, error) {
	return selectRegion(ctx, func(ctx context.Context, output string) error {
		cmd := exec.CommandContext(ctx, "spectacle", "--new-instance", "--background", "--region", "--nonotify", "--output", output)
		if diagnostics, err := cmd.CombinedOutput(); err != nil {
			if errors.Is(err, exec.ErrNotFound) {
				return fmt.Errorf("%w: %w", ErrRegionToolUnavailable, err)
			}
			return fmt.Errorf("run Spectacle: %w: %s", err, diagnostics)
		}
		return nil
	})
}

func selectRegion(ctx context.Context, run func(context.Context, string) error) (image.Image, error) {
	dir, err := os.MkdirTemp("", "sotto-capture-")
	if err != nil {
		return nil, fmt.Errorf("create screenshot directory: %w", err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "region.png")
	err = run(ctx, path)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		// Spectacle exits successfully without writing a file on Escape.
		return nil, context.Canceled
	}
	if err != nil {
		return nil, fmt.Errorf("open captured region: %w", err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		return nil, fmt.Errorf("read captured region dimensions: %w", err)
	}
	if err := ValidateSelection(cfg.Width, cfg.Height); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRegionLimit, err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		return nil, fmt.Errorf("rewind captured region: %w", err)
	}
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode captured region: %w", err)
	}
	return img, nil
}
