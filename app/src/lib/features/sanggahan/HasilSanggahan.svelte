<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { DISPUTE_STATUS } from './labels';
  import type { DisputeDetail } from './types';

  interface Props {
    dispute: DisputeDetail;
  }

  let { dispute }: Props = $props();
</script>

{#if dispute.resolved_at}
  <section aria-labelledby="berita-acara" class="rounded-kartu bg-lembar p-5 shadow-lembar">
    <h2 id="berita-acara" class="text-judul-kartu font-bold">
      Berita Acara Penyelesaian Sanggahan
    </h2>
    <p class="mt-2 text-kecil">
      {DISPUTE_STATUS[dispute.status]} pada {formatDate(dispute.resolved_at)}.
    </p>
    {#if dispute.correction}
      <p class="mt-2 text-kecil">
        Dokumen Koreksi <span class="font-mono">{dispute.correction.number}</span> berlaku, segel
        <span class="font-mono">{dispute.correction.seal_code}</span>.
      </p>
    {/if}
    {#if dispute.seal_code}
      <p class="mt-2 text-kecil">
        Disegel dengan kode <span class="font-mono">{dispute.seal_code}</span>.
      </p>
    {/if}
  </section>
{/if}
