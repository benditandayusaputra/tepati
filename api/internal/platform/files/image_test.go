package files

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func gradient(width, height int, inverted bool) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			value := uint8(x * 255 / width)
			if inverted {
				value = 255 - value
			}
			img.Set(x, y, color.RGBA{value, uint8(y * 255 / height), 128, 255})
		}
	}
	return img
}

func encodeJPEG(t *testing.T, img image.Image, quality int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, img, &jpeg.Options{Quality: quality}); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestBR_SIG_10_ReencodedSameImageIsSimilar(t *testing.T) {
	original, err := ProcessImage(encodeJPEG(t, gradient(320, 240, false), 95))
	if err != nil {
		t.Fatal(err)
	}
	reencoded, err := ProcessImage(encodeJPEG(t, gradient(320, 240, false), 40))
	if err != nil {
		t.Fatal(err)
	}
	if !AreSimilar(original.DHash, reencoded.DHash) {
		t.Fatalf("want similar, distance %d", HammingDistance(original.DHash, reencoded.DHash))
	}
}

func TestBR_SIG_10_DifferentImageIsFar(t *testing.T) {
	first, err := ProcessImage(encodeJPEG(t, gradient(320, 240, false), 90))
	if err != nil {
		t.Fatal(err)
	}
	second, err := ProcessImage(encodeJPEG(t, gradient(320, 240, true), 90))
	if err != nil {
		t.Fatal(err)
	}
	if AreSimilar(first.DHash, second.DHash) {
		t.Fatalf("want different, distance %d", HammingDistance(first.DHash, second.DHash))
	}
}

func TestBR_SIG_08_ReencodeKeepsTypeAndDimensions(t *testing.T) {
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, gradient(64, 48, false)); err != nil {
		t.Fatal(err)
	}
	processed, err := ProcessImage(buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if processed.ContentType != "image/png" || processed.Width != 64 || processed.Height != 48 || len(processed.SHA256) != 32 {
		t.Fatalf("unexpected %+v", processed.ContentType)
	}
}

func TestNFR_10_RejectsNonImageAndOversize(t *testing.T) {
	if _, err := ProcessImage([]byte("%PDF-1.7 bukan gambar")); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("want ErrUnsupportedType, got %v", err)
	}
	if _, err := ProcessImage(make([]byte, MaxBytes+1)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("want ErrTooLarge, got %v", err)
	}
}
