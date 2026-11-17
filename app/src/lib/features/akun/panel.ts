import type { IconName } from '#lib/ui/ikon.ts';
import type { IllustrationID } from '#lib/ui/ilustrasi/index.ts';

export interface AccountPanel {
  illustration: IllustrationID;
  title: string;
  points: { icon: IconName; label: string }[];
}

const LOGIN_PANEL: AccountPanel = {
  illustration: 'IL-02',
  title: 'Setiap kesepakatan tercatat dan disetujui dua pihak.',
  points: [
    { icon: 'passkey', label: 'Masuk dengan sidik jari atau kunci layar HP lewat passkey' },
    { icon: 'segel', label: 'Hitung Sisa, Setoran, dan perjanjian disegel' },
    { icon: 'luring', label: 'Tetap bisa mencatat saat sinyal hilang' },
  ],
};

const REGISTER_PANEL: AccountPanel = {
  illustration: 'IL-01',
  title: 'Satu akun untuk titip jual, toko, jastip, dan memesan.',
  points: [
    { icon: 'toko', label: 'Cari toko terdekat dan ajukan kerja sama' },
    { icon: 'hitung-sisa', label: 'Hitung Sisa dan Setoran tanpa buku tulis' },
    { icon: 'pembukuan', label: 'Pembukuan SAK EMKM terisi sendiri' },
  ],
};

export function panelFor(pathname: string): AccountPanel {
  return pathname.startsWith('/daftar') ? REGISTER_PANEL : LOGIN_PANEL;
}
