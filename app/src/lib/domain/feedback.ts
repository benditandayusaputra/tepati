import type { ToastItem } from './toast';

const FIRST_SERVER_STATUS = 500;
const SERVER_FAILURE_CODES = ['INTERNAL', 'SERVICE_UNAVAILABLE'];
const RETRY_LABEL = 'Coba lagi';

export function isServerFailure(failure: { status?: number; code?: string }): boolean {
  if (failure.status !== undefined && failure.status >= FIRST_SERVER_STATUS) return true;
  return SERVER_FAILURE_CODES.includes(failure.code ?? '');
}

export function retryToast(message: string, retry: () => void): Omit<ToastItem, 'id'> {
  return { tone: 'gagal', message, action: { label: RETRY_LABEL, onSelect: retry } };
}
