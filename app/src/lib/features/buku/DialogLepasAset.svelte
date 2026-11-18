<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { RECEIVED_IN } from './labels-laporan';
  import type { Asset } from './types';

  interface Props {
    asset: Asset;
    today: string;
    isOpen: boolean;
    onDone: (message: string) => void;
  }

  let { asset, today, isOpen = $bindable(), onDone }: Props = $props();
  const action = new ActionState();
  let disposedOn = $derived(today);
  let proceeds = $state<number | null>(0);
  let paidTo = $state('CASH');

  function dispose(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: `/ledger/assets/${encodeURIComponent(asset.id)}/dispose`,
      body: { proceeds: proceeds ?? 0, paid_to: paidTo, disposed_on: disposedOn },
      onDone: () => {
        isOpen = false;
        onDone(`${asset.name} dilepas.`);
      },
    });
  }
</script>

<Dialog title="Lepas {asset.name}" bind:isOpen>
  <form id="lepas-aset" class="mt-4 flex flex-col gap-4" onsubmit={dispose}>
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    <Isian
      label="Tanggal lepas"
      name="disposed_on"
      type="date"
      max={today}
      required
      error={action.fields.disposed_on}
      bind:value={disposedOn}
    />
    <IsianRupiah
      label="Hasil penjualan"
      name="proceeds"
      error={action.fields.proceeds}
      bind:amount={proceeds}
    />
    <Pilihan
      label="Uang diterima di"
      name="paid_to"
      options={optionsOf(RECEIVED_IN)}
      bind:value={paidTo}
    />
    <p class="text-kecil text-tinta-redup">
      Isi 0 bila aset dibuang tanpa hasil. Laba atau rugi pelepasan dibukukan otomatis. Tanggal
      lepas harus setelah bulan penyusutan terakhir yang sudah diposting.
    </p>
  </form>
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isOpen = false)}>Batal</Tombol>
    <Tombol type="submit" form="lepas-aset" isBusy={action.isBusy}>Lepas aset</Tombol>
  {/snippet}
</Dialog>
