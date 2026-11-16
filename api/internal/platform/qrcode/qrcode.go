package qrcode

import (
	"fmt"

	"rsc.io/qr"
)

const moduleScale = 8

type Encoder struct{}

func (Encoder) PNG(text string) ([]byte, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil, fmt.Errorf("encode qr: %w", err)
	}
	code.Scale = moduleScale
	return code.PNG(), nil
}
