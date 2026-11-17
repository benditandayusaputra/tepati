<script lang="ts">
  import { goto } from '$app/navigation';
  import { zoneLabel } from '#lib/domain/zones.ts';
  import { HANDOVERS, SCHEMES } from '#lib/features/jastip/labels.ts';
  import { SessionForm } from '#lib/features/jastip/session-form.svelte.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  const SHIPPING: Record<string, string> = {
    ACTUAL_CAPPED: 'Dihitung saat kirim dengan batas',
    FLAT: 'Tetap',
    FREE: 'Gratis',
  };

  let { data }: PageProps = $props();
  const form = new SessionForm();
  const action = new ActionState();
  let timezone = $derived(data.organization?.timezone ?? 'Asia/Jakarta');

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run<{ id: string }>({
      method: 'POST',
      path: '/jastip/sessions',
      body: form.body(timezone),
      onDone: (created) => goto(`/app/jastip/sesi/${created.id}`),
    });
  }
</script>

<svelte:head>
  <title>Buat sesi jastip: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Buat sesi jastip</h1>
<p class="mt-1 text-tinta-redup">Semua jam dalam zona {zoneLabel(timezone)}.</p>
<form class="mt-6 flex max-w-3xl flex-col gap-4" onsubmit={submit}>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <Isian
    label="Judul sesi"
    name="title"
    required
    maxlength={80}
    bind:value={form.title}
    error={action.fields.title}
  />
  <IsianPanjang
    label="Deskripsi"
    name="description"
    maxlength={1000}
    bind:value={form.description}
  />
  <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-3">
    <Isian
      label="Batas pesan"
      name="order_deadline"
      type="datetime-local"
      required
      bind:value={form.orderDeadline}
      error={action.fields.order_deadline}
    />
    <Isian
      label="Mulai belanja"
      name="shop_start"
      type="datetime-local"
      required
      bind:value={form.shopStart}
      error={action.fields.shop_start}
    />
    <Isian
      label="Selesai belanja"
      name="shop_end"
      type="datetime-local"
      required
      bind:value={form.shopEnd}
    />
    <Isian
      label="Perkiraan tiba dari"
      name="arrive_from"
      type="date"
      required
      bind:value={form.arriveFrom}
      error={action.fields.arrive_from}
    />
    <Isian
      label="Perkiraan tiba sampai"
      name="arrive_to"
      type="date"
      required
      bind:value={form.arriveTo}
    />
    <Isian
      label="Kuota pesanan"
      name="order_quota"
      type="number"
      min="1"
      max="200"
      bind:value={form.orderQuota}
      error={action.fields.order_quota}
    />
  </div>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-3">
    <Pilihan
      label="Serah terima"
      name="handover"
      options={optionsOf(HANDOVERS)}
      bind:value={form.handover}
    />
    {#if form.handover !== 'MEETUP'}
      <Pilihan
        label="Model ongkir"
        name="shipping_model"
        options={optionsOf(SHIPPING)}
        bind:value={form.shippingModel}
        error={action.fields.shipping_model}
      />
      {#if form.shippingModel === 'ACTUAL_CAPPED'}
        <IsianRupiah
          label="Perkiraan ongkir"
          name="shipping_estimate"
          bind:amount={form.shippingEstimate}
        />
        <IsianRupiah label="Batas ongkir" name="shipping_cap" bind:amount={form.shippingCap} />
      {:else if form.shippingModel === 'FLAT'}
        <IsianRupiah label="Ongkir tetap" name="shipping_flat" bind:amount={form.shippingFlat} />
      {/if}
    {/if}
  </div>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-3">
    <Isian
      label="Upah jasa (%)"
      name="fee"
      type="number"
      min="1"
      max="30"
      step="0.5"
      bind:value={form.feePercent}
      error={action.fields.fee_bps}
    />
    <Pilihan
      label="Skema bayar"
      name="scheme"
      options={optionsOf(SCHEMES)}
      bind:value={form.scheme}
      error={action.fields.schemes}
    />
    {#if form.scheme === 'DEPOSIT'}
      <Isian
        label="DP (%)"
        name="deposit"
        type="number"
        min="10"
        max="90"
        bind:value={form.depositPercent}
      />
    {/if}
  </div>
  <Tombol type="submit" isBusy={action.isBusy}>Simpan draf sesi</Tombol>
</form>
