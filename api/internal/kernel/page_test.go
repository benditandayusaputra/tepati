package kernel_test

import (
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type pagedRow struct {
	At time.Time
	ID [16]byte
}

func pagedRows(count int) []pagedRow {
	start := time.Date(2026, 11, 17, 3, 0, 0, 0, time.UTC)
	rows := make([]pagedRow, 0, count)
	for index := range count {
		rows = append(rows, pagedRow{At: start.Add(-time.Duration(index) * time.Minute), ID: [16]byte{byte(index)}})
	}
	return rows
}

func cursorOfRow(row pagedRow) kernel.Cursor {
	return kernel.Cursor{At: row.At, ID: row.ID}
}

func TestSpec26_8_PageOfCutsAtPageSizeAndCursorsLastItem(t *testing.T) {
	cases := []struct {
		name      string
		rows      int
		wantItems int
		hasNext   bool
	}{
		{name: "daftar kosong tanpa halaman berikutnya", rows: 0, wantItems: 0},
		{name: "tepat satu halaman tanpa halaman berikutnya", rows: kernel.ListPageSize, wantItems: kernel.ListPageSize},
		{name: "satu baris lebih memotong dan memberi kursor", rows: kernel.ListFetchLimit, wantItems: kernel.ListPageSize, hasNext: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows := pagedRows(tc.rows)
			page := kernel.PageOf(rows, cursorOfRow)
			if len(page.Items) != tc.wantItems || (page.Next != nil) != tc.hasNext {
				t.Fatalf("page = %d items, next %v", len(page.Items), page.Next)
			}
			if page.Items == nil {
				t.Fatal("items must not be nil")
			}
			if tc.hasNext && *page.Next != cursorOfRow(rows[kernel.ListPageSize-1]) {
				t.Fatalf("next = %+v, want cursor of the last kept row", *page.Next)
			}
		})
	}
}
