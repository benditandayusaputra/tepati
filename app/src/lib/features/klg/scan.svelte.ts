import { currentStep, inPersonCode, payloadHash } from '#lib/domain/inperson.ts';
import { confirmationKey, keyBytes, type ConfirmationKey } from '#lib/offline/keys.ts';
import { parseChallenge, type Challenge } from './challenge';
import { readQrFromFile } from './read-qr';

export interface KnownPartner {
  id: string;
  name: string;
}

export const SCAN_MESSAGES = {
  unreadable: 'QR tidak terbaca. Ambil foto lebih dekat dan terang.',
  notChallenge: 'QR ini bukan permintaan Konfirmasi Langsung.',
  notPartner: 'Catatan ini bukan untuk kemitraan Anda.',
  noKey: 'Kunci konfirmasi belum ada di perangkat ini. Buka halaman ini sekali saat ada sinyal.',
  declined: 'Tidak sesuai. Saat daring, tolak catatan ini dari halaman titipan.',
};

export class ScanState {
  key = $state<ConfirmationKey | null>(null);
  challenge = $state<Challenge | null>(null);
  partnerName = $state('');
  message = $state('');
  code = $state('');

  async loadKey() {
    this.key = await confirmationKey();
  }

  async read(file: File, partners: KnownPartner[]) {
    this.reset();
    const text = await readQrFromFile(file);
    if (text === null) {
      this.message = SCAN_MESSAGES.unreadable;
      return;
    }
    const challenge = parseChallenge(text);
    if (challenge === null) {
      this.message = SCAN_MESSAGES.notChallenge;
      return;
    }
    const partner = partners.find((item) => item.id === challenge.payload.partnership_id);
    if (!partner) {
      this.message = SCAN_MESSAGES.notPartner;
      return;
    }
    this.challenge = challenge;
    this.partnerName = partner.name;
  }

  async approve() {
    if (!this.challenge) return;
    if (!this.key) {
      this.message = SCAN_MESSAGES.noKey;
      return;
    }
    const hash = await payloadHash(this.challenge.payload);
    this.code = await inPersonCode(keyBytes(this.key), hash, currentStep());
  }

  decline() {
    this.reset();
    this.message = SCAN_MESSAGES.declined;
  }

  reset() {
    this.challenge = null;
    this.message = '';
    this.code = '';
  }
}
