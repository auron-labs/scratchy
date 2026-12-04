package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestTrayIconIsATemplatePNG(t *testing.T) {
	icon := trayIconPNG()
	img, err := png.Decode(bytes.NewReader(icon))
	if err != nil {
		t.Fatalf("decode tray icon: %v", err)
	}
	if img.Bounds().Dx() != 16 || img.Bounds().Dy() != 16 {
		t.Fatalf("tray icon size = %vx%v, want 16x16", img.Bounds().Dx(), img.Bounds().Dy())
	}
}
