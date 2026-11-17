<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { usePwa } from './pwa.svelte';

  const pwa = usePwa();
  let isDismissed = $state(false);
</script>

{#if pwa.shouldInvite && !isDismissed}
  <aside
    aria-labelledby="judul-pasang"
    class="mb-5 flex flex-wrap items-center gap-4 rounded-kartu bg-karbon-lembut p-4"
  >
    <span class="text-karbon"><Ikon name="pasang-hp" size={28} /></span>
    <div class="min-w-0 flex-1">
      <h2 id="judul-pasang" class="font-bold">Pasang Tepati di HP</h2>
      <p class="text-kecil text-tinta-redup">
        {pwa.isIos
          ? 'Ketuk tombol Bagikan di Safari, lalu pilih Tambahkan ke Layar Utama.'
          : 'Buka lebih cepat dari layar utama dan tetap bisa mencatat tanpa sinyal.'}
      </p>
    </div>
    <div class="flex gap-2">
      {#if pwa.installEvent}
        <Tombol onclick={() => pwa.install()}>Pasang</Tombol>
      {/if}
      <Tombol variant="garis" onclick={() => (isDismissed = true)}>Nanti saja</Tombol>
    </div>
  </aside>
{/if}
