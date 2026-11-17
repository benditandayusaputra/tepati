export const ENTRY_KINDS: Record<string, string> = {
  AUTO: 'Otomatis',
  MANUAL: 'Manual',
  OPENING: 'Saldo awal',
  REVERSAL: 'Pembalik',
  DEPRECIATION: 'Penyusutan',
  CLOSING: 'Penutup',
};

export const CONFIRMATIONS: Record<string, string> = {
  COUNTERPARTY_CONFIRMED: 'Disetujui pihak lawan',
  SELF_RECORDED: 'Dicatat sendiri',
};

export const UNITS: Record<string, string> = {
  GRAM: 'gram',
  MILLILITER: 'mililiter',
  PIECE: 'butir',
  SHEET: 'lembar',
  ITEM: 'buah',
};

export const MATERIAL_KINDS: Record<string, string> = {
  RAW: 'Bahan baku',
  PACKAGING: 'Kemasan',
};

export const PAID_FROM: Record<string, string> = {
  CASH: 'Kas',
  BANK: 'Bank dan dompet digital',
  PAYABLE: 'Utang usaha',
};

export const QUICK_TYPES: Record<string, string> = {
  MONEY_OUT: 'Uang keluar',
  MONEY_IN: 'Uang masuk',
  TRANSFER: 'Pindah kas',
  CAPITAL: 'Setor modal',
  DRAWING: 'Ambil prive',
  PAY_DEBT: 'Bayar utang',
};

export const CASH_ACCOUNTS: Record<string, string> = {
  '1101': 'Kas',
  '1102': 'Bank dan dompet digital',
};

export const ASSET_ACCOUNTS: Record<string, string> = {
  '1503': 'Peralatan dan mesin',
  '1504': 'Kendaraan',
  '1505': 'Inventaris toko',
  '1502': 'Bangunan',
  '1501': 'Tanah',
};

export const DEPRECIATION_METHODS: Record<string, string> = {
  STRAIGHT_LINE: 'Garis lurus',
  DECLINING_BALANCE: 'Saldo menurun',
};

export const TAXPAYER_FORMS: Record<string, string> = {
  INDIVIDUAL: 'Orang pribadi',
  SOLE_COMPANY: 'Perseroan perorangan',
  COOPERATIVE: 'Koperasi',
  OTHER: 'CV, firma, PT, atau lainnya',
};
