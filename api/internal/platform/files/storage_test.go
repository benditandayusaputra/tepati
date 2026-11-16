package files

import (
	"errors"
	"testing"
)

func TestDiskStorageRoundTripAndRejectsTraversal(t *testing.T) {
	storage, err := NewDiskStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.Put("bukti/2026/abc-123.jpg", []byte("isi")); err != nil {
		t.Fatal(err)
	}
	data, err := storage.Get("bukti/2026/abc-123.jpg")
	if err != nil || string(data) != "isi" {
		t.Fatalf("want round trip, got %q %v", data, err)
	}
	for _, key := range []string{"../luar.jpg", "a/../../b.png", "/mutlak.jpg", "tanpa-ekstensi"} {
		if err := storage.Put(key, []byte("x")); !errors.Is(err, ErrInvalidKey) {
			t.Errorf("%q: want ErrInvalidKey, got %v", key, err)
		}
	}
}
