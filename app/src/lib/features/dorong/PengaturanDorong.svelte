<script lang="ts">
  import Tombol from '#lib/ui/Tombol.svelte';
  import { enablePush, sendTestPush, type PushState } from './push';

  const MESSAGES: Record<PushState, string> = {
    UNSUPPORTED:
      'Peramban ini belum mendukung pemberitahuan dorong. Di iPhone, pasang Tepati ke Layar Utama lebih dulu. Email tetap dikirim untuk peristiwa penting.',
    DENIED: 'Izin pemberitahuan ditolak. Ubah izin di pengaturan peramban lalu coba lagi.',
    READY: 'Pemberitahuan dorong aktif di perangkat ini.',
    FAILED: 'Pemberitahuan dorong belum bisa diaktifkan. Coba lagi nanti.',
  };
  let pushState = $state<PushState | null>(null);
  let isBusy = $state(false);
  let testMessage = $state('');

  async function enable() {
    isBusy = true;
    pushState = await enablePush();
    isBusy = false;
  }

  async function test() {
    testMessage = (await sendTestPush())
      ? 'Pemberitahuan uji dikirim.'
      : 'Pemberitahuan uji gagal dikirim.';
  }
</script>

<section
  aria-labelledby="pemberitahuan-dorong"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="pemberitahuan-dorong" class="text-judul-kartu font-bold">Pemberitahuan dorong</h2>
  <p class="text-kecil text-tinta-redup">
    Kabar mendesak seperti toko tutup atau barang tiba muncul di HP walau aplikasi tertutup. Isinya
    hanya judul singkat tanpa nilai uang.
  </p>
  {#if pushState}<p role="status" class="text-kecil font-semibold">{MESSAGES[pushState]}</p>{/if}
  {#if testMessage}<p role="status" class="text-kecil">{testMessage}</p>{/if}
  <div class="flex flex-wrap gap-2">
    <Tombol {isBusy} onclick={() => void enable()}>Aktifkan pemberitahuan dorong</Tombol>
    <Tombol variant="garis" onclick={() => void test()}>Uji kirim</Tombol>
  </div>
</section>
