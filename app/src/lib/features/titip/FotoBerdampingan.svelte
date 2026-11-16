<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { STAGE_LABELS } from './labels';
  import type { DropEvidence } from './records';

  interface Props {
    evidence: DropEvidence[];
    timezone: string;
  }

  let { evidence, timezone }: Props = $props();
  let sent = $derived(evidence.filter((item) => item.stage === 'DISPATCH'));
  let received = $derived(evidence.filter((item) => item.stage !== 'DISPATCH'));
</script>

{#if evidence.length > 0}
  <section aria-labelledby="foto-bukti" class="rounded-kartu bg-lembar p-5 shadow-lembar">
    <h2 id="foto-bukti" class="text-judul-kartu font-bold">Foto bukti</h2>
    <div class="mt-3 grid grid-cols-2 gap-4">
      {#each [{ title: 'Saat dikirim', items: sent }, { title: 'Saat tiba dan diterima', items: received }] as column (column.title)}
        <div class="flex flex-col gap-2">
          <h3 class="text-kecil font-bold">{column.title}</h3>
          {#each column.items as item (item.file_id)}
            <figure class="flex flex-col gap-1">
              <img
                src="/api/files/{item.file_id}"
                alt="{STAGE_LABELS[item.stage] ?? item.stage} {formatDateTimeInZone(
                  item.at,
                  timezone,
                )}"
                class="aspect-square w-full rounded-kontrol object-cover"
              />
              <figcaption class="text-[13px] text-tinta-redup">
                {STAGE_LABELS[item.stage] ?? item.stage}
              </figcaption>
            </figure>
          {:else}
            <p class="text-kecil text-tinta-redup">Belum ada foto.</p>
          {/each}
        </div>
      {/each}
    </div>
  </section>
{/if}
