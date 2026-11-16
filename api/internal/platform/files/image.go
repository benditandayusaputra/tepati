package files

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"math/bits"
	"net/http"
)

const (
	MaxBytes          = 1 << 20
	jpegQuality       = 85
	dhashWidth        = 9
	dhashHeight       = 8
	similarityMaximum = 6
	contentTypeJPEG   = "image/jpeg"
	contentTypePNG    = "image/png"
)

var (
	ErrTooLarge        = errors.New("file larger than 1 MB")
	ErrUnsupportedType = errors.New("only JPG and PNG images are accepted")
)

type ProcessedImage struct {
	Bytes       []byte
	ContentType string
	Width       int
	Height      int
	SHA256      []byte
	DHash       uint64
}

func ProcessImage(data []byte) (ProcessedImage, error) {
	if len(data) > MaxBytes {
		return ProcessedImage{}, ErrTooLarge
	}
	contentType := http.DetectContentType(data)
	if contentType != contentTypeJPEG && contentType != contentTypePNG {
		return ProcessedImage{}, ErrUnsupportedType
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return ProcessedImage{}, fmt.Errorf("%w: %w", ErrUnsupportedType, err)
	}
	encoded, err := reencode(decoded, contentType)
	if err != nil {
		return ProcessedImage{}, err
	}
	if len(encoded) > MaxBytes {
		return ProcessedImage{}, ErrTooLarge
	}
	sum := sha256.Sum256(encoded)
	bounds := decoded.Bounds()
	return ProcessedImage{
		Bytes: encoded, ContentType: contentType, Width: bounds.Dx(), Height: bounds.Dy(),
		SHA256: sum[:], DHash: DHash(decoded),
	}, nil
}

func reencode(decoded image.Image, contentType string) ([]byte, error) {
	var output bytes.Buffer
	var err error
	if contentType == contentTypePNG {
		err = png.Encode(&output, decoded)
	} else {
		err = jpeg.Encode(&output, decoded, &jpeg.Options{Quality: jpegQuality})
	}
	if err != nil {
		return nil, fmt.Errorf("re-encode image: %w", err)
	}
	return output.Bytes(), nil
}

func DHash(img image.Image) uint64 {
	luma := sampleLuma(img)
	var hash uint64
	for row := range dhashHeight {
		for column := range dhashWidth - 1 {
			hash <<= 1
			if luma[row][column] > luma[row][column+1] {
				hash |= 1
			}
		}
	}
	return hash
}

func sampleLuma(img image.Image) [dhashHeight][dhashWidth]uint32 {
	var luma [dhashHeight][dhashWidth]uint32
	bounds := img.Bounds()
	for row := range dhashHeight {
		for column := range dhashWidth {
			x := bounds.Min.X + (2*column+1)*bounds.Dx()/(2*dhashWidth)
			y := bounds.Min.Y + (2*row+1)*bounds.Dy()/(2*dhashHeight)
			red, green, blue, _ := img.At(x, y).RGBA()
			luma[row][column] = (299*red + 587*green + 114*blue) / 1000
		}
	}
	return luma
}

func HammingDistance(a, b uint64) int {
	return bits.OnesCount64(a ^ b)
}

func AreSimilar(a, b uint64) bool {
	return HammingDistance(a, b) <= similarityMaximum
}
