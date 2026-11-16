package numbering

import "testing"

func TestBR_JDW_10_AND_7_1_NumberFormat(t *testing.T) {
	cases := map[string]string{
		Format("PT", "202612", 14, 4): "PT-202612-0014",
		Format("PKS", "202611", 1, 5): "PKS-202611-00001",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("want %s, got %s", want, got)
		}
	}
}
