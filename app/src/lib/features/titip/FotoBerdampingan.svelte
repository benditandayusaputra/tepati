<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import { SvelteSet } from 'svelte/reactivity';
  import { evidencePlaceOf, STAGE_LABELS } from './labels';
  import type { DropEvidence } from './records';

  interface Props {
    evidence: DropEvidence[];
    timezone: string;
    storeName: string;
  }

  let { evidence, timezone, storeName }: Props = $props();
  let sent = $derived(evidence.filter((item) => item.stage === 'DISPATCH'));
  let received = $derived(evidence.filter((item) => item.stage !== 'DISPATCH'));
  const failedFileIDs = new SvelteSet<string>();
</script>

{#snippet missingPhoto(caption: string)}
  <div
    class="flex aspect-square w-full flex-col items-center justify-center gap-2 rounded-kontrol border-2 border-dashed border-garis-isian bg-kanvas text-tinta-redup"
  >
    <span class="grid size-12 place-items-center rounded-full bg-karbon-lembut text-karbon">
      <Ikon name="kamera" size={24} />
    </span>
    <span class="text-kecil font-semibold">{caption}</span>
  </div>
{/snippet}

<section aria-labelledby="foto-bukti" class="rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 id="foto-bukti" class="text-judul-kartu font-bold">Foto bukti</h2>
  <div class="mt-3 grid grid-cols-2 gap-4">
    {#each [{ title: 'Saat dikirim', items: sent }, { title: 'Saat tiba dan diterima', items: received }] as column (column.title)}
      <div class="flex flex-col gap-2">
        <h3 class="text-kecil font-bold">{column.title}</h3>
        {#each column.items as item (item.file_id)}
          {@const label = STAGE_LABELS[item.stage] ?? item.stage}
          {@const takenAt = formatDateTimeInZone(item.at, timezone)}
          {@const place = evidencePlaceOf(item.distance_bucket, storeName)}
          <figure class="flex flex-col gap-1">
            {#if failedFileIDs.has(item.file_id)}
              {@render missingPhoto('Foto tidak dapat dimuat')}
            {:else}
              <img
                src="/api/files/{item.file_id}"
                alt="{label} {takenAt}, {place}"
                class="aspect-square w-full rounded-kontrol bg-karbon-lembut object-cover"
                onerror={() => failedFileIDs.add(item.file_id)}
              />
            {/if}
            <figcaption class="flex flex-col gap-0.5 text-[13px] text-tinta-redup">
              <span class="font-semibold text-tinta">{label}</span>
              <span class="inline-flex items-center gap-1">
                <Ikon name="jam" size={14} />{takenAt}
              </span>
              <span class="inline-flex items-start gap-1">
                <Ikon name="lokasi" size={14} /><span>{place}</span>
              </span>
            </figcaption>
          </figure>
        {:else}
          {@render missingPhoto('Tidak ada foto')}
        {/each}
      </div>
    {/each}
  </div>
</section>
