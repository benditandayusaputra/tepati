import { zoneLabel } from './zones';

export type HandoverStage = 'KIRIM' | 'TIBA' | 'TERIMA' | 'GAGAL';

export interface StampInput {
  documentNumber: string;
  stage?: HandoverStage;
  takenAt: Date;
  timezone: string;
}

export function photoStampText(input: StampInput): string {
  const format = new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
    timeZone: input.timezone,
  });
  const moment = format.format(input.takenAt).replace(',', '');
  const parts = [
    'Tepati',
    input.documentNumber,
    input.stage ?? '',
    `${moment} ${zoneLabel(input.timezone)}`,
  ];
  return parts.filter((part) => part !== '').join(', ');
}
