import { redirect, type RequestEvent } from '@sveltejs/kit';
import type { Book } from '#lib/features/buku/types.ts';
import { periodOf, type PeriodRange } from '#lib/features/buku/period.ts';

export function activeBook(book: Book): Book {
  if (!book.is_active) redirect(303, '/app/buku');
  return book;
}

export function periodFor(event: RequestEvent, book: Book): PeriodRange {
  return periodOf(event.url, book.today);
}
