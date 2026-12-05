package selection

import (
	"errors"
	"os/exec"
	"testing"
)

func TestReadPrimary(t *testing.T) {
	// A primary read must not pass arbitrarily large output to translation,
	// even if exec copies from a pipe using a fast path.
	for _, tt := range []struct {
		name, script, text string
		want               error
	}{
		{"exact text", "printf 'line 1\nline 2'", "line 1\nline 2", nil},
		{"empty", "echo 'Nothing is copied' >&2; exit 1", "", ErrNoPrimarySelection},
		{"oversize", "head -c 100000 /dev/zero", "", ErrSelectionTooLong},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			sel, err := readPrimary(exec.CommandContext(ctx, "sh", "-c", tt.script), ctx)
			if !errors.Is(err, tt.want) || sel.Text != tt.text {
				t.Fatalf("text = %q, error = %v", sel.Text, err)
			}
		})
	}
}
