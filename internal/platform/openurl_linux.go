package platform

import (
	"fmt"

	"github.com/egoist/mygo"
)

func OpenInBrowser(url string) error {
	if err := mygo.Shell.OpenExternal(url); err != nil {
		return fmt.Errorf("open browser: %w", err)
	}
	return nil
}
