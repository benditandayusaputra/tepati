<script lang="ts">
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import BarisBelanja from './BarisBelanja.svelte';
  import type { ShoppingPlace } from './belanja';
  import { PLACE_UNKNOWN } from './labels';

  interface Props {
    place: ShoppingPlace;
    sessionCode: string;
    isRecordingOpen: boolean;
    timezone: string;
  }

  let { place, sessionCode, isRecordingOpen, timezone }: Props = $props();
  const id = $props.id();
  let photos = $state<string[]>([]);
  let hasPending = $derived(
    place.items.some((item) => item.lines.some((line) => line.status === 'PENDING')),
  );
  let canShareReceipt = $derived(isRecordingOpen && hasPending && place.place !== PLACE_UNKNOWN);

  function stamp(): string {
    return photoStampText({
      documentNumber: sessionCode,
      stage: 'KIRIM',
      takenAt: new Date(),
      timezone,
    });
  }
</script>

<section
  aria-labelledby="{id}-tempat"
  class="flex flex-col gap-4 rounded-kartu bg-lembar p-4 laptop:p-5"
>
  <h2 id="{id}-tempat" class="text-judul-kartu font-bold">{place.place}</h2>
  {#if canShareReceipt}
    <FotoBukti label="Foto struk di {place.place}" bind:photos {stamp} max={1} />
    {#if photos[0]}<p class="text-kecil text-tinta-redup">Memakai foto struk {place.place}.</p>{/if}
  {/if}
  {#each place.items as item (item.name)}
    <div class="flex flex-col gap-2">
      <div class="flex flex-wrap items-baseline justify-between gap-2">
        <h3 class="font-bold">{item.name}</h3>
        <p class="text-kecil angka">{item.bought} dari {item.qty} terbeli</p>
      </div>
      <ul class="grid grid-cols-[minmax(0,1fr)] gap-3 desktop:grid-cols-2">
        {#each item.lines as line (line.id)}
          <BarisBelanja
            {line}
            canRecord={isRecordingOpen}
            sharedReceipt={photos[0] ?? null}
            {timezone}
          />
        {/each}
      </ul>
    </div>
  {/each}
</section>
