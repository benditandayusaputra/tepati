<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import { formatDate } from '#lib/domain/dates.ts';
  import { useOutbox, type OutboxStatus } from '#lib/offline/outbox.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';

  const outbox = useOutbox();
  const STATUS: Record<OutboxStatus, string> = {
    WAITING: 'Menunggu sinyal',
    SENT: 'Terkirim',
    FAILED: 'Ditolak server',
  };
</script>

<svelte:head>
  <title>Antrean: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Antrean catatan"
  icon="luring"
  tone="umum"
  description="Catatan yang dibuat tanpa sinyal terkirim sendiri saat sinyal kembali, berurutan per mitra."
/>

{#if outbox.entries.length === 0}
  <p class="mt-6 text-kecil text-tinta-redup">Tidak ada catatan di antrean.</p>
{:else}
  <ul class="mt-6 flex flex-col gap-3">
    {#each outbox.entries as entry (entry.id)}
      <li class="flex flex-col gap-2 rounded-kartu bg-lembar p-4 shadow-lembar">
        <p class="font-semibold">{entry.label}</p>
        <p class="text-kecil">
          {STATUS[entry.status]}. Dicatat {formatDate(entry.recordedAt)}{entry.sentAt
            ? `, terkirim ${formatDate(entry.sentAt)}`
            : ''}
        </p>
        {#if entry.error}<p role="alert" class="text-kecil text-cap-merah">{entry.error}</p>{/if}
        <div class="flex flex-wrap gap-2">
          {#if entry.link}<Tombol variant="garis" href={entry.link}>Tinjau</Tombol>{/if}
          {#if entry.status !== 'SENT'}
            <Tombol isBusy={outbox.isSending} onclick={() => void outbox.retry(entry.id)}
              >Kirim sekarang</Tombol
            >
          {/if}
          <Tombol variant="tolak" onclick={() => void outbox.discard(entry.id)}>Buang</Tombol>
        </div>
      </li>
    {/each}
  </ul>
{/if}
