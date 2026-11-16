package qrcode_test

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/platform/qrcode"
)

func TestEncoderProducesScaledPNG(t *testing.T) {
	data, err := qrcode.Encoder{}.PNG("https://tepati.id/p/roti-mas-anton/ROT-0001")
	if err != nil {
		t.Fatal(err)
	}
	image, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("output is not png: %v", err)
	}
	if width := image.Bounds().Dx(); width < 200 {
		t.Fatalf("qr width %d too small to scan from packaging", width)
	}
}
