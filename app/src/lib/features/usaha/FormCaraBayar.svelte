<script lang="ts">
  import AmbilFoto from '#lib/features/berkas/AmbilFoto.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PaymentState } from './payment.svelte';

  interface Props {
    payment: PaymentState;
  }

  let { payment }: Props = $props();
  let method = $state('BANK_TRANSFER');
  let bankName = $state('');
  let accountNumber = $state('');
  let accountHolder = $state('');
  let note = $state('');
  let qrisFileID: string | null = $state(null);

  const METHODS = [
    { value: 'BANK_TRANSFER', label: 'Transfer bank' },
    { value: 'QRIS', label: 'QRIS' },
    { value: 'CASH', label: 'Tunai' },
  ];

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void payment.add({
      method,
      bank_name: bankName,
      account_number: accountNumber,
      account_holder: accountHolder,
      qris_file_id: method === 'QRIS' ? qrisFileID : null,
      note,
    });
  }
</script>

<form class="flex flex-col gap-4" onsubmit={submit}>
  <Pilihan label="Jenis" name="method" options={METHODS} bind:value={method} />
  {#if method === 'BANK_TRANSFER'}
    <Isian
      label="Nama bank"
      name="bank_name"
      required
      bind:value={bankName}
      error={payment.fieldErrors.bank_name}
    />
    <Isian
      label="Nomor rekening"
      name="account_number"
      inputmode="numeric"
      required
      bind:value={accountNumber}
      error={payment.fieldErrors.account_number}
    />
    <Isian
      label="Nama pemilik rekening"
      name="account_holder"
      required
      bind:value={accountHolder}
      error={payment.fieldErrors.account_holder}
    />
  {:else if method === 'QRIS'}
    <AmbilFoto label="Unggah gambar QRIS" purpose="QRIS" onUploaded={(id) => (qrisFileID = id)} />
    {#if qrisFileID}
      <p role="status" class="text-kecil font-semibold text-cap-hijau">
        Gambar QRIS siap disimpan.
      </p>
    {/if}
    {#if payment.fieldErrors.qris_file_id}
      <p class="text-[13px] font-semibold text-cap-merah">{payment.fieldErrors.qris_file_id}</p>
    {/if}
  {/if}
  <Isian
    label="Catatan"
    name="note"
    maxlength={120}
    bind:value={note}
    error={payment.fieldErrors.note}
  />
  <Tombol type="submit" isBusy={payment.isBusy}>Tambah cara bayar</Tombol>
</form>
