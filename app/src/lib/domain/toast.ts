export type ToastTone = 'info' | 'berhasil' | 'gagal';

export interface ToastAction {
  label: string;
  href?: string;
  onSelect?: () => void;
}

export interface ToastItem {
  id: number;
  tone: ToastTone;
  message: string;
  action?: ToastAction;
}

export const MAX_TOASTS = 3;
const TOAST_MS = 6000;

export function withToast(items: ToastItem[], item: ToastItem): ToastItem[] {
  return [...items, item].slice(-MAX_TOASTS);
}

export function withoutToast(items: ToastItem[], id: number): ToastItem[] {
  return items.filter((item) => item.id !== id);
}

export function durationOf(item: ToastItem): number | null {
  return item.action ? null : TOAST_MS;
}
