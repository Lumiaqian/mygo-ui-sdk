package uitest

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

// SaveThemeSnapshots writes stem-light.png and stem-dark.png into dir. An
// empty dir skips rendering. Pass the tester's current host appearance as
// initialDark so it can be restored even after an export error. The tester's
// clock advances one second per capture.
func SaveThemeSnapshots(t *ui.Tester, dir, stem string, initialDark bool) error {
	if dir == "" {
		return nil
	}
	if stem == "" || filepath.Base(stem) != stem {
		return fmt.Errorf("invalid snapshot stem %q", stem)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	defer t.SetDark(initialDark)
	if err := writeThemePNG(t, filepath.Join(dir, stem+"-light.png"), false); err != nil {
		return err
	}
	return writeThemePNG(t, filepath.Join(dir, stem+"-dark.png"), true)
}

func writeThemePNG(t *ui.Tester, path string, dark bool) error {
	t.SetDark(dark)
	t.Advance(time.Second)
	t.Frame()
	return writeSnapshotPNG(t, path)
}

func writeSnapshotPNG(t *ui.Tester, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(file, t.Image())
	closeErr := file.Close()
	if err != nil {
		return err
	}
	return closeErr
}
