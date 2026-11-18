import type { IconName } from '#lib/ui/ikon.ts';

export interface IconPoint {
  icon: IconName;
  title: string;
  body: string;
}

export const PROBLEMS: IconPoint[] = [
  {
    icon: 'masalah-sisa',
    title: 'Titip 20, katanya laku 15',
    body: 'Jumlah sisa tidak tercatat, lalu diperdebatkan saat setoran.',
  },
  {
    icon: 'toko-tutup',
    title: 'Datang pagi, warung tutup',
    body: 'Penitip sudah berangkat membawa roti, toko lupa mengabari.',
  },
  {
    icon: 'jam',
    title: 'Setoran tertunda tanpa catatan',
    body: 'Tidak ada bukti siapa berutang berapa sejak kapan.',
  },
];

export const SAFEGUARDS: IconPoint[] = [
  {
    icon: 'passkey',
    title: 'Masuk dengan passkey',
    body: 'Sidik jari atau kunci layar HP, tanpa kata sandi yang bisa dicuri.',
  },
  {
    icon: 'segel',
    title: 'Dokumen disegel',
    body: 'Setiap dokumen yang disetujui punya kode yang bisa dicek siapa saja di halaman Cek.',
  },
  {
    icon: 'kamera',
    title: 'Foto langsung dari kamera',
    body: 'Foto kirim dan terima diambil lewat kamera aplikasi, tidak bisa diambil dari galeri.',
  },
  {
    icon: 'lonceng',
    title: 'Kabar dalam hitungan detik',
    body: 'Pengumuman tutup, hitung sisa, dan tagihan langsung muncul di HP pihak lain.',
  },
  {
    icon: 'luring',
    title: 'Tetap jalan tanpa sinyal',
    body: 'Hitung sisa dan serah terima bisa dikerjakan luring, lalu tersinkron sendiri.',
  },
  {
    icon: 'pembukuan',
    title: 'Pembukuan SAK EMKM',
    body: 'Neraca, laba rugi, jurnal, dan penyusutan aset terisi dari transaksi harian.',
  },
];

export interface RoleCard {
  icon: IconName;
  title: string;
  who: string;
  benefits: string[];
  action: string;
  tone: 'jual' | 'toko' | 'jastip';
}

export const ROLES: RoleCard[] = [
  {
    icon: 'akun',
    title: 'Penitip',
    who: 'Pembuat roti, kue, keripik, dan makanan rumahan yang menitip di banyak warung.',
    benefits: [
      'Tahu barang ada di toko mana dan sisanya berapa',
      'Dapat kabar tutup sebelum berangkat mengantar',
      'Melihat laba per toko dan HPP setiap produk',
    ],
    action: 'Daftar sebagai penitip',
    tone: 'jual',
  },
  {
    icon: 'toko',
    title: 'Toko dan warung',
    who: 'Warung, kantin, koperasi, dan toko kelontong yang menerima titipan.',
    benefits: [
      'Hitung sisa selesai dalam hitungan detik',
      'Satu daftar tugas untuk semua penitip',
      'Setoran jelas, tidak ada salah paham',
    ],
    action: 'Daftar sebagai toko',
    tone: 'toko',
  },
  {
    icon: 'tas',
    title: 'Jastiper dan pemesan',
    who: 'Yang belanja titipan dari kota lain, beserta para pemesannya.',
    benefits: [
      'Batas harga disepakati sebelum belanja',
      'Struk berfoto untuk setiap barang',
      'DP atau lunas, semuanya tercatat',
    ],
    action: 'Buka sesi jastip',
    tone: 'jastip',
  },
];
