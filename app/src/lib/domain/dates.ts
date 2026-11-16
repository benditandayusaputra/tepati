const DATE_FORMAT = new Intl.DateTimeFormat('id-ID', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  timeZone: 'Asia/Jakarta',
});

export function formatDate(iso: string): string {
  return `${DATE_FORMAT.format(new Date(iso))} WIB`;
}
