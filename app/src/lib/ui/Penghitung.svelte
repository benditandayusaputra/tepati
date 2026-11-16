<script lang="ts">
  interface Props {
    label: string;
    value: number;
    min?: number;
    max?: number;
    caption?: string;
    isDisabled?: boolean;
  }

  let {
    label,
    value = $bindable(),
    min = 0,
    max = 10_000,
    caption,
    isDisabled = false,
  }: Props = $props();

  const REPEAT_DELAY_MS = 400;
  const REPEAT_INTERVAL_MS = 90;
  let repeatTimer: ReturnType<typeof setTimeout> | undefined;

  function step(delta: number) {
    value = Math.min(max, Math.max(min, value + delta));
  }

  function startRepeat(delta: number) {
    stopRepeat();
    repeatTimer = setTimeout(function repeat() {
      step(delta);
      repeatTimer = setTimeout(repeat, REPEAT_INTERVAL_MS);
    }, REPEAT_DELAY_MS);
  }

  function stopRepeat() {
    clearTimeout(repeatTimer);
  }

  const buttonClass =
    'size-12 flex-none rounded-kontrol border-[1.5px] border-garis-isian bg-lembar text-[22px] leading-none font-bold text-tinta disabled:opacity-50';
</script>

<div role="group" aria-label={label} class="flex items-center gap-2">
  {#if caption}
    <span class="text-[13px] text-tinta-redup">{caption}</span>
  {/if}
  <button
    type="button"
    class={buttonClass}
    aria-label="Kurangi {label}"
    disabled={isDisabled || value <= min}
    onclick={() => step(-1)}
    onpointerdown={() => startRepeat(-1)}
    onpointerup={stopRepeat}
    onpointerleave={stopRepeat}>-</button
  >
  <span aria-live="polite" class="min-w-[34px] text-center font-mono text-2xl font-semibold">
    {value}
  </span>
  <button
    type="button"
    class={buttonClass}
    aria-label="Tambah {label}"
    disabled={isDisabled || value >= max}
    onclick={() => step(1)}
    onpointerdown={() => startRepeat(1)}
    onpointerup={stopRepeat}
    onpointerleave={stopRepeat}>+</button
  >
</div>
