package tahoe

import (
	"bytes"
	"github.com/egoist/mygo/plugins/sfsymbols"
	"testing"
)

func TestNativeSymbol(t *testing.T) {
	if !sfsymbols.Available() {
		t.Skip("SF Symbols unavailable on this host")
	}
	if bytes.Equal(iconPixels(Config{}, "xmark", nil), iconPixels(Config{}, "nonexistent.tahoe.test.symbol", nil)) {
		t.Fatal("native xmark did not paint")
	}
}
