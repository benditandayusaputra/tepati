import { tick } from 'svelte';
import type { Attachment } from 'svelte/attachments';

const INVALID_FIELD = '[aria-invalid="true"]';

type ScrollBox = Pick<HTMLElement, 'scrollWidth' | 'clientWidth' | 'tabIndex' | 'removeAttribute'>;

export async function focusFirstInvalid(root: ParentNode): Promise<void> {
  await tick();
  root.querySelector<HTMLElement>(INVALID_FIELD)?.focus();
}

export const focusableWhenScrollable: Attachment<HTMLElement> = (element) => {
  const observer = new ResizeObserver(() => syncScrollFocus(element));
  for (const target of [element, ...element.children]) observer.observe(target);
  return () => observer.disconnect();
};

export function syncScrollFocus(element: ScrollBox): void {
  if (element.scrollWidth > element.clientWidth) element.tabIndex = 0;
  else element.removeAttribute('tabindex');
}
