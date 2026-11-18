import { tick } from 'svelte';

const INVALID_FIELD = '[aria-invalid="true"]';

export async function focusFirstInvalid(root: ParentNode): Promise<void> {
  await tick();
  root.querySelector<HTMLElement>(INVALID_FIELD)?.focus();
}
