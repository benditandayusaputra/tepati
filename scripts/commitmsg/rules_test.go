package main

import (
	"strings"
	"testing"
)

func TestRK_GIT_CommitMessageCases(t *testing.T) {
	teamEmails := []string{"rina@contoh.id"}
	cases := []struct {
		name     string
		message  string
		isPassed bool
	}{
		{"fitur rencana antar", "✨ tambah rencana antar dengan batas jawab toko", true},
		{"uji AK-2", "✅ tambah uji AK-2 jurnal hitung sisa", true},
		{"migrasi pengumuman tutup", "🗃️ tambah tabel pengumuman tutup dan ketepatannya", true},
		{"gitmoji tanpa pemilih variasi", "🗃 tambah tabel pengumuman tutup", true},
		{"huruf besar dan titik", "✨ Tambah rencana antar.", false},
		{"tanpa gitmoji", "update", false},
		{"nomor tahap", "✨ tahap 3 selesai", false},
		{"nomor kartu", "✨ selesaikan K-07", false},
		{"ringkasan umum", "🐛 perbaikan", false},
		{"trailer AI", "🐛 perbaiki tenggat 48 jam saat libur\n\nCo-Authored-By: Claude <noreply@anthropic.com>", false},
		{"kata terlarang di badan", "♻️ rapikan alokasi FEFO\n\nGenerated with Claude Code", false},
		{"co-author anggota tim", "✅ tambah uji AK-7\n\nCo-Authored-By: Rina <rina@contoh.id>", true},
		{"co-author bukan anggota tim", "✅ tambah uji AK-7\n\nCo-Authored-By: Budi <budi@contoh.id>", false},
		{"ringkasan 80 karakter", "✨ " + strings.Repeat("a", 78), false},
		{"badan tanpa baris kosong", "✨ tambah rencana antar\nalasannya panjang", false},
		{"badan dengan ID spesifikasi", "✨ tambah pengumuman tutup\n\nMenutup FR-JDW-03 dan BR-JDW-03.", true},
		{"emoji robot", "✨ tambah jadwal 🤖", false},
		{"baris komentar git diabaikan", "✨ tambah jadwal toko\n# Please enter the commit message", true},
		{"pesan kosong", "\n\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			violations := Check(tc.message, teamEmails)
			if isPassed := len(violations) == 0; isPassed != tc.isPassed {
				t.Fatalf("want passed=%v, got violations %v", tc.isPassed, violations)
			}
		})
	}
}

func TestRK_GIT_10_PullRequestBodyRejectsAttribution(t *testing.T) {
	if len(CheckPullRequestBody("Ringkasan perubahan\n\nGenerated with Claude Code")) == 0 {
		t.Fatal("want violation for attribution in PR body")
	}
	if len(CheckPullRequestBody("Menutup FR-AUTH-01.")) != 0 {
		t.Fatal("want clean PR body to pass")
	}
}
