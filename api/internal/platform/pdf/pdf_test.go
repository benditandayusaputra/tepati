package pdf

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func sampleDocument(sections int) Document {
	document := Document{
		Title: "Perjanjian Kerja Sama Titip Jual", Number: "PKS-202612-00001", VerifyCode: "ABCD-EFGH-IJKL-MNOP",
		CheckURL: "https://tepati.test/cek/ABCD-EFGH-IJKL-MNOP", EffectiveAt: time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC),
		Summary:        []string{"Barang tak laku dikembalikan dan tidak dibayar.", "Bila Anda diam 48 jam, catatan dianggap sesuai."},
		Parties:        []string{"Penitip: Roti Mas Anton, Jl. Kawi 3, Malang", "Toko: Warung Bu Sri, Jl. Ijen 5, Malang"},
		Signatures:     []Signature{{Label: "Penawaran", Name: "Anton Wijaya", Title: "Pemilik", OrgName: "Roti Mas Anton", SignedAt: "1 Dec 2026 09.00 WIB", Method: "PASSKEY_STEP_UP"}},
		OfferHash:      strings.Repeat("a", 64),
		AcceptanceHash: strings.Repeat("b", 64),
		DocumentHash:   strings.Repeat("c", 64),
		Notice:         "Dokumen elektronik ini ditandatangani secara elektronik tanpa sertifikat elektronik.",
	}
	for index := range sections {
		document.Sections = append(document.Sections, Section{Heading: "Pasal", Paragraphs: []string{strings.Repeat("Toko menjual dengan harga jual yang disepakati. ", 12+index%3)}})
	}
	return document
}

func TestNFR_05_RenderProducesSmallMultiPagePDF(t *testing.T) {
	output, err := Render(sampleDocument(19))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(output, []byte("%PDF-")) || len(output) > 1<<20 {
		t.Fatalf("want PDF under 1 MB, got %d bytes", len(output))
	}
	if bytes.Count(output, []byte("/Type /Page\n")) < 2 && bytes.Count(output, []byte("/Type /Page ")) < 2 {
		pages := bytes.Count(output, []byte("/Type /Page"))
		if pages < 3 {
			t.Fatalf("want several pages for 19 sections, got marker count %d", pages)
		}
	}
}

func TestFR_DOC_07_QRImageIsScaledWithQuietZone(t *testing.T) {
	img, err := qrImage("https://tepati.test/cek/ABCD-EFGH-IJKL-MNOP")
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() < 200 {
		t.Fatalf("want scaled QR image, got %d px", img.Bounds().Dx())
	}
	corner := img.At(img.Bounds().Dx()/2, 2)
	if red, _, _, _ := corner.RGBA(); red == 0 {
		t.Fatal("want white quiet zone at the top edge")
	}
}
