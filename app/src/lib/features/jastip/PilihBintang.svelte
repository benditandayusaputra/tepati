<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import { RATING_SCALE, RATING_WORDS } from './labels';

  interface Props {
    name: string;
    value?: number;
  }

  const STAR_SIZE = 28;

  let { name, value = $bindable(0) }: Props = $props();
  const stars = Array.from({ length: RATING_SCALE }, (_, index) => index + 1);
</script>

<fieldset class="flex flex-col gap-1">
  <legend class="text-kecil font-semibold">Bintang</legend>
  <div class="flex gap-1">
    {#each stars as star (star)}
      <label
        class="relative inline-flex min-h-11 min-w-11 items-center justify-center rounded-kontrol has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-karbon {star <=
        value
          ? 'text-cap-kuning [&_svg]:fill-current'
          : 'text-tinta-redup'}"
      >
        <input
          type="radio"
          {name}
          value={star}
          bind:group={value}
          class="absolute inset-0 size-full cursor-pointer appearance-none opacity-0"
        />
        <Ikon name="bintang" size={STAR_SIZE} />
        <span class="sr-only">{star} bintang</span>
      </label>
    {/each}
  </div>
  <p class="min-h-5 text-kecil text-tinta-redup">{RATING_WORDS[value] ?? ''}</p>
</fieldset>
