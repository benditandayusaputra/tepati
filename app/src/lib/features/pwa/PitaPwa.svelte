<script lang="ts">
  import Tombol from '#lib/ui/Tombol.svelte';
  import { usePwa } from './pwa.svelte';

  const pwa = usePwa();
</script>

{#if pwa.isOffline}
  <p
    role="status"
    class="sticky top-0 z-30 bg-salinan-jastip px-4 py-2 text-center text-kecil font-semibold text-cap-kuning"
  >
    Kamu sedang luring. Yang tampil adalah data terakhir, dan catatan baru menunggu di antrean.
  </p>
{/if}
{#if pwa.waitingWorker}
  <div
    role="status"
    class="fixed inset-x-4 bottom-24 z-40 mx-auto flex max-w-[520px] flex-wrap items-center justify-between gap-3 rounded-kartu bg-tinta p-4 text-putih laptop:bottom-6"
  >
    <span class="font-semibold">Versi baru Tepati sudah siap.</span>
    <Tombol variant="garis" onclick={() => pwa.useNewVersion()}>Muat ulang</Tombol>
  </div>
{/if}
