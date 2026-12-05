package app

import (
	"github.com/egoist/mygo"

	"sotto/internal/capture"
)

func (a *application) platformMenuItems() []*mygo.MenuItem { return nil }

func (a *application) readyPlatform() {}

func (a *application) startScreenshot(task *entryTask) {
	// Spectacle returns pixels without their logical screen origin.
	a.snip.ShowSystemRegion(task, a.screenshotEngine(task.ocr), task.source(), capture.SelectRegion)
}
