package capture

import (
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestSystemRegionUsesAndRemovesPrivateOutput(t *testing.T) {
	// The desktop tool may exit with no file on Escape, or leave invalid data.
	for _, mode := range []string{"submit", "escape", "invalid", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var dir string
			img, err := selectRegion(ctx, func(_ context.Context, path string) error {
				dir = filepath.Dir(path)
				switch mode {
				case "escape":
					return nil
				case "invalid":
					return os.WriteFile(path, []byte("not a PNG"), 0o600)
				case "cancel":
					cancel()
				}
				f, err := os.Create(path)
				if err != nil {
					return err
				}
				defer f.Close()
				return png.Encode(f, image.NewRGBA(image.Rect(0, 0, 48, 32)))
			})
			if mode == "submit" {
				if err != nil || img.Bounds().Size() != image.Pt(48, 32) {
					t.Fatalf("selected image = %v, error = %v", img, err)
				}
			} else if mode == "invalid" {
				if err == nil || errors.Is(err, context.Canceled) || img != nil {
					t.Fatalf("invalid output: image = %v, error = %v", img, err)
				}
			} else if !errors.Is(err, context.Canceled) || img != nil {
				t.Fatalf("canceled output: image = %v, error = %v", img, err)
			}
			if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("private region directory was not removed: %v", err)
			}
		})
	}
}
