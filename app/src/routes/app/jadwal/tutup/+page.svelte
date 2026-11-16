<script lang="ts">
  import DaftarTutup from '#lib/features/jadwal/DaftarTutup.svelte';
  import { CLOSURE_KIND_LABELS, type ClosureKind } from '#lib/features/jadwal/types.ts';
  import { zoneLabel } from '#lib/domain/zones.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  let failure = $derived(form && 'message' in form ? form : null);
  let values: Record<string, string> = $derived(failure?.values ?? {});
  let errors: Record<string, string> = $derived(failure?.errors ?? {});
  let announced = $derived(form && 'closure' in form ? form.closure : null);

  const KINDS = (Object.keys(CLOSURE_KIND_LABELS) as ClosureKind[]).map((kind) => ({
    value: kind,
    label: CLOSURE_KIND_LABELS[kind],
  }));
</script>

<svelte:head>
  <title>Umumkan tutup: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Umumkan tutup</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Ketepatan pemberitahuan dihitung per mitra saat pengumuman tersimpan dan tidak dihitung ulang. Jam
  dalam zona {zoneLabel(data.store.timezone)}.
</p>

{#if announced}
  <section aria-labelledby="tersimpan" class="mt-6 max-w-[640px]">
    <h2 id="tersimpan" role="status" class="mb-3 text-judul-kartu font-bold">
      Pengumuman {announced.number} tersimpan
    </h2>
    <DaftarTutup closures={[announced]} timezone={data.store.timezone} canCancel={false} />
    <Tombol class="mt-4" variant="garis" href="/app/jadwal">Kembali ke jadwal</Tombol>
  </section>
{:else}
  <form method="POST" class="mt-6 flex max-w-[640px] flex-col gap-4">
    <Pilihan
      label="Jenis tutup"
      name="kind"
      options={KINDS}
      value={values.kind ?? 'PLANNED'}
      error={errors.kind}
    />
    <div class="grid grid-cols-[minmax(0,1fr)] gap-4 tablet:grid-cols-2">
      <Isian
        label="Mulai tutup"
        name="starts_at"
        type="datetime-local"
        required
        value={values.starts_at ?? ''}
        error={errors.starts_at}
      />
      <Isian
        label="Buka kembali"
        name="ends_at"
        type="datetime-local"
        required
        value={values.ends_at ?? ''}
        error={errors.ends_at}
      />
    </div>
    <IsianPanjang
      label="Alasan"
      name="reason"
      maxlength={200}
      hint="Wajib untuk tutup darurat dan keadaan kahar."
      value={values.reason ?? ''}
      error={errors.reason}
    />
    <Isian
      label="Sediakan waktu ambil barang sampai"
      name="pickup_until"
      type="datetime-local"
      hint="Isi bila ada barang mudah basi yang perlu diambil penitip."
      value={values.pickup_until ?? ''}
      error={errors.pickup_until}
    />
    {#if failure}
      <p role="alert" class="font-semibold text-cap-merah">{failure.message}</p>
    {/if}
    <Tombol type="submit">Umumkan</Tombol>
  </form>
{/if}
