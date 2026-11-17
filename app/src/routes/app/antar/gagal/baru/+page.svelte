<script lang="ts">
  import { goto } from '$app/navigation';
  import { currentPosition } from '#lib/domain/location.ts';
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import { FAILED_REASONS } from '#lib/features/antar/labels.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();
  let photos = $state<string[]>([]);
  let reason = $state('STORE_CLOSED');
  let reasons = $derived(
    data.planID ? FAILED_REASONS : { STORE_CLOSED: FAILED_REASONS.STORE_CLOSED ?? '' },
  );

  function stamp(): string {
    return photoStampText({
      documentNumber: `Antar ${data.partnership.partner_name}`,
      stage: 'GAGAL',
      takenAt: new Date(),
      timezone: data.partnership.store_timezone,
    });
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    const [photo] = photos;
    if (!photo) return;
    const position = await currentPosition();
    await action.run<{ id: string }>({
      method: 'POST',
      path: '/failed-deliveries',
      body: {
        partnership_id: data.partnership.id,
        plan_id: data.planID,
        reason,
        photo_file_id: photo,
        latitude: position?.latitude ?? null,
        longitude: position?.longitude ?? null,
      },
      onDone: (created) => goto(`/app/antar/gagal/${created.id}`),
    });
  }
</script>

<svelte:head>
  <title>Catat antar gagal: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Catat antar gagal di {data.partnership.partner_name}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Hanya di jam terima toko. Ambil foto di lokasi dengan kamera. Toko punya 72 jam untuk menolak.
  Bila diam, biaya antar gagal dari Kesepakatan masuk Setoran berikutnya.
</p>

<form class="mt-6 flex max-w-lg flex-col gap-4" onsubmit={submit}>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <Pilihan label="Alasan" name="reason" options={optionsOf(reasons)} bind:value={reason} />
  <FotoBukti label="Ambil foto di lokasi" bind:photos {stamp} max={1} />
  <Tombol type="submit" variant="tolak" isBusy={action.isBusy} disabled={photos.length === 0}
    >Simpan catatan antar gagal</Tombol
  >
</form>
