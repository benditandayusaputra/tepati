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

func TestFR_DSH_01_JastipKindsLinkToOrder(t *testing.T) {
	cases := map[string]string{
		"JASTIP_PAYMENT_REVIEW": GroupMoney, "JASTIP_REFUND_PAY": GroupMoney, "JASTIP_UPFRONT_PAY": GroupMoney,
		"JASTIP_LINE_APPROVAL": GroupApproval, "JASTIP_BILL_REVIEW": GroupApproval,
		"JASTIP_LINE_WAITING": GroupWaiting, "JASTIP_BILL_WAITING": GroupWaiting,
	}
	for code, group := range cases {
		kind, found := KindOf(code)
		if !found || kind.Group != group || kind.LinkFor("abc") != "/app/jastip/pesanan/abc" {
			t.Fatalf("%s = %+v", code, kind)
		}
		if kind.IsWaiting != (group == GroupWaiting) {
			t.Fatalf("%s waiting = %v", code, kind.IsWaiting)
		}
	}
}
