<script lang="ts">
  import { retryToast } from '#lib/domain/feedback.ts';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { currentPushState, disablePush, enablePush, sendTestPush, type PushState } from './push';

  const MESSAGES: Record<PushState, string> = {
    UNSUPPORTED:
      'Peramban ini belum mendukung pemberitahuan dorong. Di iPhone, pasang Tepati ke Layar Utama lebih dulu. Email tetap dikirim untuk peristiwa penting.',
    DENIED: 'Izin pemberitahuan ditolak. Ubah izin di pengaturan peramban lalu coba lagi.',
    READY: 'Pemberitahuan dorong aktif di perangkat ini.',
    OFF: 'Pemberitahuan dorong belum aktif di perangkat ini.',
    FAILED: 'Pemberitahuan dorong belum bisa diaktifkan. Coba lagi nanti.',
  };
  const toasts = useToasts();
  let pushState = $state<PushState | null>(null);
  let isBusy = $state(false);

  $effect(() => {
    void currentPushState().then((state) => {
      if (pushState === null) pushState = state;
    });
  });

  async function change(action: () => Promise<PushState>) {
    isBusy = true;
    pushState = await action();
    isBusy = false;
  }

  async function test() {
    if (await sendTestPush()) {
      toasts.show({ tone: 'berhasil', message: 'Pemberitahuan uji dikirim.' });
      return;
    }
    toasts.show(retryToast('Pemberitahuan uji gagal dikirim.', () => void test()));
  }
</script>

<section aria-labelledby="perangkat-ini" class="flex flex-col gap-3 rounded-kartu bg-lembar p-5">
  <h2 id="perangkat-ini" class="text-judul-kartu font-bold">Perangkat ini</h2>
  <p class="text-kecil text-tinta-redup">
    Kabar mendesak seperti toko tutup atau barang tiba muncul di HP walau aplikasi tertutup. Isinya
    hanya judul singkat tanpa nilai uang.
  </p>
  {#if pushState}<p role="status" class="text-kecil font-semibold">{MESSAGES[pushState]}</p>{/if}
  <div class="flex flex-wrap gap-2">
    {#if pushState === 'READY'}
      <Tombol variant="garis" {isBusy} onclick={() => void change(disablePush)}>
        Matikan di perangkat ini
      </Tombol>
      <Tombol variant="garis" onclick={() => void test()}>Uji kirim</Tombol>
    {:else if pushState !== 'UNSUPPORTED'}
      <Tombol {isBusy} onclick={() => void change(enablePush)}>
        Aktifkan pemberitahuan dorong
      </Tombol>
    {/if}
  </div>
</section>
