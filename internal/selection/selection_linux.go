package selection

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"

	"sotto/internal/translate"
)

func grab(ctx context.Context) (Selection, error) {
	// PRIMARY is separate from the clipboard used by explicit Copy and Paste.
	// Request it only on a shortcut, without taking ownership of either offer.
	return readPrimary(exec.CommandContext(ctx, "wl-paste", "--primary", "--no-newline", "--type", "text"), ctx)
}

type primaryText struct {
	bytes    bytes.Buffer
	overflow bool
}

func (b *primaryText) Write(p []byte) (int, error) {
	if len(p) > translate.MaxInputRunes*utf8.UTFMax-b.bytes.Len() {
		b.overflow = true
		return 0, ErrSelectionTooLong
	}
	return b.bytes.Write(p)
}

func readPrimary(cmd *exec.Cmd, ctx context.Context) (Selection, error) {
	var out primaryText
	var diagnostic bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &diagnostic
	err := cmd.Run()
	switch {
	case ctx.Err() != nil:
		return Selection{}, ctx.Err()
	case out.overflow:
		return Selection{}, ErrSelectionTooLong
	case errors.Is(err, exec.ErrNotFound):
		return Selection{}, fmt.Errorf("%w: %w", ErrPrimaryUnavailable, err)
	case err != nil:
		if strings.TrimSpace(diagnostic.String()) == "Nothing is copied" {
			return Selection{}, ErrNoPrimarySelection
		}
		return Selection{}, fmt.Errorf("read Wayland primary selection: %w: %s", err, strings.TrimSpace(diagnostic.String()))
	case strings.TrimSpace(out.bytes.String()) == "":
		return Selection{}, ErrNoPrimarySelection
	default:
		return Selection{Text: out.bytes.String(), Via: "primary"}, nil
	}
}

func grabUIA(ctx context.Context) (Selection, error) {
	return Selection{}, ErrUnsupported
}

func grabClipboard(ctx context.Context) (Selection, error) {
	return Selection{}, ErrUnsupported
}

func WatchWindowLeave(hwnd uintptr, changed func(PrimaryPress)) (func(), error) {
	return nil, ErrUnsupported
}

func CapturePrimaryPress() PrimaryPress { return PrimaryPress{} }

func WindowOwnsForeground(hwnd uintptr) bool { return false }

func prepare(_ string, _ selectionTrigger, _ bool) (func(context.Context) (Selection, error), func(context.Context) error) {
	return grab, func(context.Context) error { return ErrUnsupported }
}

func SelectionPointerScreenPoint(point mygo.Point) mygo.Point { return point }

func WatchSelectionPointer(func(SelectionPointer)) (func(), error) { return nil, ErrUnsupported }
