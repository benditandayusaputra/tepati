import type { IllustrationID } from '#lib/ui/ilustrasi/index.ts';
import type { IconName } from '#lib/ui/ikon.ts';

export type FlowKind = 'jual' | 'jastip';

export interface FlowStep {
  icon: IconName;
  title: string;
  actor: string;
  body: string;
  proof: string;
  art: IllustrationID;
}

export const FLOW_LABELS: Record<FlowKind, string> = { jual: 'Titip jual', jastip: 'Jastip' };

export const FLOWS: Record<FlowKind, FlowStep[]> = {
  jual: [
    {
      icon: 'perjanjian',
      title: 'Kenalan dan sepakat',
      actor: 'Penitip dan toko',
      body: 'Penitip menemukan toko lewat Cari Mitra. Keduanya menyepakati harga, komisi, jam terima barang, dan batas kabar tutup.',
      proof: 'Perjanjian Kerja Sama, ditandatangani dengan passkey',
      art: 'IL-02',
    },
    {
      icon: 'kalender',
      title: 'Rencana antar',
      actor: 'Penitip mengajukan, toko mengonfirmasi',
      body: 'Penitip memilih jam antar. Sehari sebelumnya toko ditanya apakah besok buka, dan jawabannya langsung sampai ke HP penitip.',
      proof: 'kabar tutup tercatat beserta jamnya',
      art: 'IL-03',
    },
    {
      icon: 'kamera',
      title: 'Kirim dengan bukti foto',
      actor: 'Penitip',
      body: 'Barang difoto lewat kamera aplikasi sebelum berangkat. Surat Jalan mencatat jumlah, jam berangkat, dan siapa yang mengantar.',
      proof: 'Surat Jalan dan foto kirim',
      art: 'IL-04',
    },
    {
      icon: 'kotak',
      title: 'Diterima di toko',
      actor: 'Toko',
      body: 'Toko memeriksa jumlah dan kondisi, lalu memotret barang saat tiba. Foto kirim dan foto terima tampil berdampingan.',
      proof: 'foto terima dan log perjalanan barang',
      art: 'IL-05',
    },
    {
      icon: 'hitung-sisa',
      title: 'Hitung sisa bersama',
      actor: 'Toko menghitung, penitip menyetujui',
      body: 'Toko mengisi sisa barang dengan penghitung besar. Penitip punya 48 jam untuk setuju, atau menolak dengan alasan dan foto.',
      proof: 'lembar Hitung Sisa dengan cap Sesuai',
      art: 'IL-06',
    },
    {
      icon: 'dompet',
      title: 'Setoran',
      actor: 'Toko membayar, penitip mengonfirmasi',
      body: 'Toko membayar sesuai hitungan yang disetujui. Biaya antar gagal karena toko tutup tanpa kabar ikut dihitung di sini.',
      proof: 'Setoran dan bukti bayar',
      art: 'IL-07',
    },
    {
      icon: 'pembukuan',
      title: 'Buku terisi sendiri',
      actor: 'Otomatis untuk keduanya',
      body: 'Langkah yang sudah disetujui langsung menjadi jurnal. HPP, laba per toko, neraca, dan laba rugi siap diunduh kapan saja.',
      proof: 'laporan keuangan PDF bersegel',
      art: 'IL-08',
    },
  ],
  jastip: [
    {
      icon: 'lokasi',
      title: 'Buka sesi',
      actor: 'Jastiper',
      body: 'Jastiper mengumumkan tujuan belanja, tanggal, upah, dan batas dana titipan yang sanggup dipegang.',
      proof: 'pengumuman sesi beserta batas dana',
      art: 'IL-09',
    },
    {
      icon: 'keranjang',
      title: 'Pesan dan bayar',
      actor: 'Pemesan',
      body: 'Pemesan memilih barang dan batas harga tertinggi, lalu membayar DP atau lunas.',
      proof: 'pesanan dan bukti DP',
      art: 'IL-10',
    },
    {
      icon: 'struk',
      title: 'Belanja dengan struk',
      actor: 'Jastiper, pemesan menyetujui bila perlu',
      body: 'Setiap barang dicentang dengan foto struk. Harga di atas batas menunggu persetujuan, dan batal sendiri bila tidak dijawab.',
      proof: 'Nota Belanja dengan foto struk',
      art: 'IL-11',
    },
    {
      icon: 'tagihan',
      title: 'Tagihan akhir',
      actor: 'Dihitung otomatis',
      body: 'Tagihan disusun dari struk ditambah upah, lalu dikurangi DP dan barang yang tidak tersedia. Kelebihan bayar dikembalikan.',
      proof: 'Tagihan Akhir',
      art: 'IL-12',
    },
    {
      icon: 'qr',
      title: 'Serah terima',
      actor: 'Jastiper dan pemesan',
      body: 'Pemesan memindai kode QR di HP jastiper saat barang diterima. Tetap bisa walau sinyal hilang.',
      proof: 'Konfirmasi Langsung lewat QR',
      art: 'IL-13',
    },
    {
      icon: 'buku',
      title: 'Tercatat di buku',
      actor: 'Otomatis',
      body: 'Upah jastip masuk buku jastiper sebagai pendapatan, dan uang titipan pemesan tercatat terpisah dari uang pribadi.',
      proof: 'buku jastiper yang terpisah',
      art: 'IL-14',
    },
  ],
};
