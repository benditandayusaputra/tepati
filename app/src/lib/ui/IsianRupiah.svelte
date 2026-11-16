<script lang="ts">
  import { formatThousands, parseRupiahInput } from '#lib/domain/rupiah.ts';

  interface Props {
    label: string;
    name: string;
    amount: number | null;
    error?: string;
  }

  let { label, name, amount = $bindable(), error }: Props = $props();

  const id = $props.id();
  let display = $derived(amount === null ? '' : formatThousands(amount));

  function onInput(event: Event & { currentTarget: HTMLInputElement }) {
    amount = parseRupiahInput(event.currentTarget.value);
    event.currentTarget.value = amount === null ? '' : formatThousands(amount);
  }
</script>

<div class="flex flex-col gap-1.5">
  <label for={id} class="text-kecil font-semibold">{label}</label>
  <div
    class="flex min-h-11 items-center rounded-kontrol border-[1.5px] bg-lembar focus-within:outline-3 focus-within:outline-offset-2 focus-within:outline-karbon {error
      ? 'border-cap-merah'
      : 'border-garis-isian'}"
  >
    <span class="pl-3.5 font-semibold text-tinta-redup" aria-hidden="true">Rp</span>
    <input
      {id}
      type="text"
      inputmode="numeric"
      autocomplete="off"
      value={display}
      oninput={onInput}
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={error ? `${id}-galat` : undefined}
      class="min-w-0 flex-1 bg-transparent py-2.5 pr-3.5 pl-1.5 text-right text-isi angka outline-none"
    />
    <input type="hidden" {name} value={amount ?? ''} />
  </div>
  {#if error}
    <p id="{id}-galat" class="text-[13px] leading-[18px] font-semibold text-cap-merah">{error}</p>
  {/if}
</div>
