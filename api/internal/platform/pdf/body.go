package pdf

import (
	"fmt"

	"github.com/signintech/gopdf"
)

const (
	titleSize          = 16
	headingSize        = 11.5
	bodySize           = 10
	smallSize          = 8.5
	bulletIndent       = 12
	sectionSpace       = 12
	paragraphGap       = 4
	keepWithNextHeight = 3 * (headingSize + lineGap)
)

func (w *writer) heading(document Document) error {
	if err := w.paragraph(fontSansBold, titleSize, 0, document.Title); err != nil {
		return err
	}
	return w.paragraph(fontMono, bodySize, 0, "Nomor "+document.Number)
}

func (w *writer) summary(document Document) error {
	if err := w.sectionTitle("Ringkasan mudah"); err != nil {
		return err
	}
	for _, point := range document.Summary {
		if err := w.paragraph(fontSans, bodySize, bulletIndent, "• "+point); err != nil {
			return err
		}
	}
	return nil
}

func (w *writer) parties(document Document) error {
	if err := w.sectionTitle("Para pihak"); err != nil {
		return err
	}
	for _, party := range document.Parties {
		if err := w.paragraph(fontSans, bodySize, 0, party); err != nil {
			return err
		}
	}
	return nil
}

func (w *writer) sections(document Document) error {
	for _, section := range document.Sections {
		if err := w.sectionTitle(section.Heading); err != nil {
			return err
		}
		for _, text := range section.Paragraphs {
			if err := w.paragraph(fontSans, bodySize, 0, text); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w *writer) signatures(document Document) error {
	if err := w.sectionTitle("Tanda tangan elektronik"); err != nil {
		return err
	}
	for _, signature := range document.Signatures {
		line := fmt.Sprintf("%s: %s, %s %s, %s, metode %s", signature.Label, signature.Name, signature.Title,
			signature.OrgName, signature.SignedAt, signature.Method)
		if err := w.paragraph(fontSans, bodySize, 0, line); err != nil {
			return err
		}
	}
	return nil
}

func (w *writer) hashes(document Document) error {
	if err := w.sectionTitle("Sidik dokumen"); err != nil {
		return err
	}
	lines := []string{"Hash penawaran " + document.OfferHash, "Hash penerimaan " + document.AcceptanceHash, "Hash dokumen " + document.DocumentHash}
	for _, line := range lines {
		if err := w.paragraph(fontMono, smallSize, 0, line); err != nil {
			return err
		}
	}
	return nil
}

func (w *writer) sectionTitle(title string) error {
	w.pdf.SetY(w.pdf.GetY() + sectionSpace)
	w.ensureSpace(keepWithNextHeight)
	return w.paragraph(fontSansBold, headingSize, 0, title)
}

func (w *writer) paragraph(font string, size float64, indent float64, text string) error {
	if err := w.pdf.SetFont(font, "", size); err != nil {
		return fmt.Errorf("set font: %w", err)
	}
	lines, err := w.pdf.SplitTextWithWordWrap(text, contentWidth-indent)
	if err != nil {
		return fmt.Errorf("wrap text: %w", err)
	}
	lineHeight := size + lineGap
	for _, line := range lines {
		w.ensureSpace(lineHeight)
		w.pdf.SetX(margin + indent)
		if err := w.pdf.CellWithOption(&gopdf.Rect{W: contentWidth - indent, H: lineHeight}, line, gopdf.CellOption{Align: gopdf.Left}); err != nil {
			return fmt.Errorf("write line: %w", err)
		}
		w.pdf.SetY(w.pdf.GetY() + lineHeight)
	}
	w.pdf.SetY(w.pdf.GetY() + paragraphGap)
	return nil
}

func (w *writer) ensureSpace(height float64) {
	if w.pdf.GetY()+height <= footerTop-10 {
		return
	}
	w.pdf.AddPage()
	w.pdf.SetY(headerBottom)
}
