package pdf

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/png"
	"time"

	"github.com/signintech/gopdf"
	"rsc.io/qr"
)

//go:embed fonts/PlusJakartaSans-Regular.ttf
var sansRegular []byte

//go:embed fonts/PlusJakartaSans-Bold.ttf
var sansBold []byte

//go:embed fonts/IBMPlexMono-Regular.ttf
var monoRegular []byte

const (
	fontSans     = "sans"
	fontSansBold = "sans-bold"
	fontMono     = "mono"
	pageWidth    = 595.0
	pageHeight   = 842.0
	margin       = 50.0
	contentWidth = pageWidth - 2*margin
	headerBottom = 100.0
	footerTop    = pageHeight - 60.0
	qrSize       = 56.0
	lineGap      = 3.0
)

type Signature struct {
	Label    string
	Name     string
	Title    string
	OrgName  string
	SignedAt string
	Method   string
}

type Section struct {
	Heading    string
	Paragraphs []string
}

type Document struct {
	Title          string
	Number         string
	VerifyCode     string
	CheckURL       string
	EffectiveAt    time.Time
	Summary        []string
	Parties        []string
	Sections       []Section
	Signatures     []Signature
	OfferHash      string
	AcceptanceHash string
	DocumentHash   string
	Notice         string
}

func Render(document Document) ([]byte, error) {
	writer, err := newWriter(document)
	if err != nil {
		return nil, err
	}
	steps := []func(Document) error{
		writer.heading, writer.summary, writer.parties, writer.sections, writer.signatures, writer.hashes,
	}
	for _, step := range steps {
		if err := step(document); err != nil {
			return nil, err
		}
	}
	if writer.failure != nil {
		return nil, writer.failure
	}
	return writer.pdf.GetBytesPdf(), nil
}

type writer struct {
	pdf     *gopdf.GoPdf
	failure error
}

func (w *writer) remember(err error) {
	if err != nil && w.failure == nil {
		w.failure = err
	}
}

func newWriter(document Document) (*writer, error) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.SetInfo(gopdf.PdfInfo{Title: document.Title + " " + document.Number, Creator: "Tepati", Producer: "Tepati", CreationDate: document.EffectiveAt})
	for name, data := range map[string][]byte{fontSans: sansRegular, fontSansBold: sansBold, fontMono: monoRegular} {
		if err := pdf.AddTTFFontData(name, data); err != nil {
			return nil, fmt.Errorf("load font %s: %w", name, err)
		}
	}
	code, err := qrImage(document.CheckURL)
	if err != nil {
		return nil, err
	}
	w := &writer{pdf: pdf}
	pdf.AddHeader(func() { w.pageHeader(document, code) })
	pdf.AddFooter(func() { w.pageFooter(document) })
	pdf.AddPage()
	pdf.SetY(headerBottom)
	return w, nil
}

func qrImage(text string) (image.Image, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil, fmt.Errorf("encode qr: %w", err)
	}
	decoded, err := png.Decode(bytes.NewReader(code.PNG()))
	if err != nil {
		return nil, fmt.Errorf("decode qr png: %w", err)
	}
	return decoded, nil
}

func (w *writer) pageHeader(document Document, code image.Image) {
	w.text(fontSansBold, 14, margin, 48, "Tepati")
	w.text(fontMono, 9, margin, 66, document.Number)
	w.remember(w.pdf.ImageFrom(code, pageWidth-margin-qrSize, 30, &gopdf.Rect{W: qrSize, H: qrSize}))
	w.text(fontMono, 7, pageWidth-margin-qrSize-12, 30+qrSize+10, document.VerifyCode)
}

func (w *writer) pageFooter(document Document) {
	w.text(fontSans, 7.5, margin, footerTop+16, "Kode dokumen "+document.VerifyCode+". Cek keaslian di "+document.CheckURL)
	w.text(fontSans, 7.5, margin, footerTop+28, document.Notice)
}

func (w *writer) text(font string, size float64, x, y float64, value string) {
	w.remember(w.pdf.SetFont(font, "", size))
	w.pdf.SetX(x)
	w.pdf.SetY(y)
	w.remember(w.pdf.Cell(nil, value))
}
