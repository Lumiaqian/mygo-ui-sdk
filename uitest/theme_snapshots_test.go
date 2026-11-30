package uitest_test

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
	"github.com/egoist/mygo/ui"
)

func TestSaveThemeSnapshots(t *testing.T) {
	var dark bool
	tester := ui.NewTester(func(c *ui.Context) {
		dark = c.Theme().Dark
		ui.Button(c, "Save")
	}, 120, 80)
	for _, initial := range []bool{false, true} {
		tester.SetDark(initial)
		dir := filepath.Join(t.TempDir(), "review")
		if err := uitest.SaveThemeSnapshots(tester, dir, "toolbar", initial); err != nil {
			t.Fatal(err)
		}
		if dark != initial {
			t.Fatalf("restored dark=%t, want %t", dark, initial)
		}
		var lightPixels []byte
		for _, theme := range []string{"light", "dark"} {
			path := filepath.Join(dir, "toolbar-"+theme+".png")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			if theme == "light" {
				lightPixels = data
			} else if bytes.Equal(lightPixels, data) {
				t.Fatal("identical light and dark captures")
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if b := img.Bounds(); b.Dx() != 120 || b.Dy() != 80 {
				t.Fatalf("%s bounds=%v", path, b)
			}
		}
	}
	before := tester.Now()
	if err := uitest.SaveThemeSnapshots(tester, "", "toolbar", true); err != nil || !tester.Now().Equal(before) {
		t.Fatalf("empty directory advanced tester or returned %v", err)
	}
}

func TestAnimatedThemeSnapshots(t *testing.T) {
	target := float32(30)
	tester := ui.NewTester(func(c *ui.Context) {
		button := ui.Button(c.Key("expand"), "Go")
		width := button.AnimateTo("width", target, ui.Animation{Duration: 8 * time.Second, Ease: ui.Linear})
		button.Width(width)
	}, 200, 80)
	target = 170
	tester.Frame()
	dir := t.TempDir()
	capture := func(stem string) {
		t.Helper()
		if err := uitest.SaveThemeSnapshots(tester, dir, stem, false); err != nil {
			t.Fatal(err)
		}
	}
	read := func(stem, theme string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, stem+"-"+theme+".png"))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	capture("moving-1")
	capture("moving-2")
	tester.Advance(8 * time.Second)
	capture("settled-1")
	capture("settled-2")
	for _, theme := range []string{"light", "dark"} {
		if bytes.Equal(read("moving-1", theme), read("moving-2", theme)) {
			t.Errorf("%s: ongoing width animation did not change the capture", theme)
		}
		if !bytes.Equal(read("settled-1", theme), read("settled-2", theme)) {
			t.Errorf("%s: settled animation produced different PNGs", theme)
		}
	}
}
