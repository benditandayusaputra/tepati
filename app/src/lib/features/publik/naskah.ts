export interface NaskahSection {
  title: string;
  points: string[];
}

export interface Naskah {
  title: string;
  lead: string;
  sections: NaskahSection[];
}

export const NASKAH_UPDATED = '18 Desember 2026';
export const CONTACT_HREF = 'https://github.com/benditandayusaputra/tepati/issues';

export const TERMS_OF_USE: Naskah = {
  title: 'Ketentuan',
  lead: 'Aturan memakai Tepati, ditulis singkat supaya bisa dibaca sampai habis sebelum mendaftar.',
  sections: [
    {
      title: 'Tentang layanan ini',
      points: [
        'Tepati adalah karya Tim Mau Daftar untuk Techcomfest 2027. Situs ini dibuka supaya bisa dicoba siapa saja, tanpa biaya.',
        'Semua data di situs ini dihapus dan diisi ulang dengan data contoh setiap malam pukul 02.30 WIB. Akun yang Anda daftarkan sendiri ikut terhapus.',
      ],
    },
    {
      title: 'Akun',
      points: [
        'Anda berusia 18 tahun ke atas dan mengisi data yang benar.',
        'Jaga kata sandi dan perangkat Anda. Semua yang disetujui dari akun Anda dianggap disetujui oleh Anda.',
        'Akun contoh dipakai bersama. Jangan memasukkan data pribadi atau foto orang lain di sana.',
      ],
    },
    {
      title: 'Catatan dan persetujuan',
      points: [
        'Titipan dan Hitung Sisa berlaku setelah disetujui kedua pihak. Bila satu pihak diam 48 jam, catatan dianggap sesuai. Hari toko tutup tidak dihitung.',
        'Catatan yang sudah disegel tidak bisa diubah. Perbaikan dilakukan lewat penolakan atau sanggahan, dan semuanya tetap tercatat.',
      ],
    },
    {
      title: 'Uang',
      points: [
        'Tepati tidak memegang uang. Setoran, uang muka, dan pengembalian dana dibayar langsung antar pengguna, lalu dicatat beserta buktinya.',
        'Pembukuan dan perkiraan PPh adalah alat bantu, bukan nasihat pajak atau hukum.',
      ],
    },
    {
      title: 'Yang tidak boleh',
      points: [
        'Menitipkan atau memesan barang yang dilarang hukum Indonesia.',
        'Mengunggah isi yang menyinggung SARA, pornografi, atau melanggar privasi orang lain.',
        'Memakai catatan palsu untuk merugikan pihak lain.',
      ],
    },
  ],
};

export const PRIVACY_POLICY: Naskah = {
  title: 'Kebijakan Privasi',
  lead: 'Data apa yang disimpan Tepati, siapa yang bisa melihatnya, dan sampai kapan.',
  sections: [
    {
      title: 'Yang disimpan',
      points: [
        'Data akun: nama, email, nomor WhatsApp, dan foto profil bila diisi. Kata sandi hanya disimpan dalam bentuk acak satu arah, dan sidik jari Anda tidak pernah keluar dari perangkat.',
        'Data usaha: nama, alamat, titik lokasi, jam buka, foto, dan cara bayar. Nomor rekening disimpan terenkripsi.',
        'Catatan kerja sama: titipan, hitungan, setoran, pesanan, perjanjian, foto bukti, dan lokasi foto bila Anda membagikannya.',
      ],
    },
    {
      title: 'Siapa yang bisa melihat',
      points: [
        'Siapa saja: nama usaha, kota, foto, jam buka, dan produk yang Anda tampilkan di direktori. Titik lokasi penitip dibulatkan.',
        'Mitra Anda: catatan dan dokumen yang melibatkan mereka.',
        'Data tidak dijual dan tidak dipakai untuk iklan.',
      ],
    },
    {
      title: 'Layanan pihak ketiga',
      points: [
        'Cloudflare Turnstile memeriksa bot di halaman masuk, daftar, dan lupa kata sandi.',
        'Gambar peta dimuat dari OpenStreetMap, CARTO, dan Esri saat Anda membuka peta.',
      ],
    },
    {
      title: 'Cookie',
      points: [
        'Tepati hanya memakai cookie untuk menjaga Anda tetap masuk. Tidak ada pelacak iklan.',
      ],
    },
    {
      title: 'Sampai kapan',
      points: [
        'Selama situs ini dipakai untuk lomba, semua data dihapus setiap malam pukul 02.30 WIB. Cadangan basis data disimpan paling lama delapan hari.',
        'Bila Tepati dipakai sungguhan, dokumen bersegel disimpan paling sedikit lima tahun setelah kerja sama berakhir, karena menjadi bukti bagi pihak lain.',
      ],
    },
    {
      title: 'Hak Anda',
      points: [
        'Profil, foto, alamat kirim, dan pemberitahuan bisa Anda ubah kapan saja di Pengaturan.',
      ],
    },
  ],
};
