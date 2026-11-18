export const WHATSAPP_SHARE = 'https://wa.me/?text=';

export function whatsAppHref(text: string, url: string): string {
  return `${WHATSAPP_SHARE}${encodeURIComponent(`${text} ${url}`)}`;
}
