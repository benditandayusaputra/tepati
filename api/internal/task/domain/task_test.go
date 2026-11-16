package domain

import (
	"testing"
)

func TestFR_DSH_03_KindsHaveGroupTitleAndLink(t *testing.T) {
	receipt, found := KindOf("RECEIPT_NEEDED")
	if !found {
		t.Fatal("receipt task missing")
	}
	if receipt.Group != GroupApproval || receipt.TitleFor("TM-202612-0001") != "Isi bukti terima Surat Jalan TM-202612-0001" {
		t.Fatalf("receipt kind = %+v", receipt)
	}
	if link := receipt.LinkFor("abc"); link != "/app/titipan/abc/terima" {
		t.Fatalf("link = %s", link)
	}
	waiting, _ := KindOf("PROPOSAL_WAITING")
	if !waiting.IsWaiting || waiting.Group != GroupWaiting {
		t.Fatalf("waiting kind = %+v", waiting)
	}
	if _, found := KindOf("UNKNOWN"); found {
		t.Fatal("unknown kind must not resolve")
	}
}
