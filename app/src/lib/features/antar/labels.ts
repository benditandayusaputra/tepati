export const PLAN_STATUS: Record<string, string> = {
  REQUESTED: 'Menunggu jawaban toko',
  RESCHEDULE_PROPOSED: 'Toko mengusulkan jam lain',
  CONFIRMED: 'Dikonfirmasi',
  DECLINED: 'Toko tidak bisa',
  UNANSWERED: 'Belum dijawab',
  CANCELLED: 'Dibatalkan',
  CANCELLED_BY_CLOSURE: 'Batal karena toko tutup',
  FULFILLED: 'Barang sudah tiba',
  FAILED_STORE: 'Antar gagal karena toko',
  NO_SHOW: 'Penitip tidak datang',
};

export const FAILED_REASONS: Record<string, string> = {
  STORE_CLOSED: 'Toko tutup di jam terima',
  REFUSED_CONFIRMED_PLAN: 'Toko menolak menerima rencana yang sudah dikonfirmasi',
};

export const FAILED_STATUS: Record<string, string> = {
  RECORDED: 'Menunggu tanggapan toko 72 jam',
  DISPUTED: 'Disanggah toko',
  CHARGED: 'Berlaku',
  WAIVED: 'Dibatalkan',
};

export const OBJECTION_REASONS: Record<string, string> = {
  WAS_OPEN: 'Toko buka saat itu',
  NOTICE_GIVEN: 'Toko sudah memberi kabar',
  FORCE_MAJEURE: 'Keadaan kahar',
  OTHER: 'Lainnya',
};
