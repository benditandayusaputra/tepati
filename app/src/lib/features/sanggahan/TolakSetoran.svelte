<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import type { SettlementDetail } from '#lib/features/titip/records.ts';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { CONSIGNOR_SETTLEMENT_REASONS } from './labels';

  interface Props {
    settlement: SettlementDetail;
  }

  let { settlement }: Props = $props();
  const action = new ActionState();
  let isOpen = $state(false);
  let reason = $state('TERMS_WRONG');
  let amount = $state<number | null>(null);
  let note = $state('');
  let isStore = $derived(settlement.my_side === 'STORE');

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: `/settlements/${settlement.id}/disputes`,
      body: {
        reason: isStore ? 'AMOUNT_TOO_HIGH' : reason,
        note,
        amount: amount ?? 0,
        evidence_file_ids: [],
      },
      success: 'Sanggahan terkirim.',
    });
  }
</script>

<section
  aria-labelledby="tolak-setoran"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="tolak-setoran" class="text-judul-kartu font-bold">
    {isStore ? 'Sanggah Setoran' : 'Tolak Setoran'}
  </h2>
  {#if action.message}<p role="status" class="font-semibold text-cap-hijau">
      {action.message}
    </p>{/if}
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if !isOpen}
    <Tombol variant="tolak" onclick={() => (isOpen = true)}>
      {isStore ? 'Sanggah nilai Setoran' : 'Tolak Setoran'}
    </Tombol>
  {:else}
    <div>
      <h3 class="text-kecil font-semibold">Hitungan keliru</h3>
      <ul class="mt-2 flex flex-col gap-2 text-kecil">
        {#each settlement.counts as count (count.id)}
          <li>
            {#if count.can_reject}
              <a class="font-semibold underline" href="/app/hitung/{count.id}?tolak=1"
                >Tolak hitungan {count.number}</a
              >
            {:else if count.status === 'DISPUTED'}
              Hitung Sisa {count.number} sedang disanggah.
            {:else}
              Hitung Sisa {count.number}: hitungan ini sudah sesuai sejak {formatDate(
                count.deemed_at,
              )}.
            {/if}
          </li>
        {/each}
      </ul>
    </div>
    <form class="flex flex-col gap-3" onsubmit={submit}>
      <h3 class="text-kecil font-semibold">
        {isStore ? 'Nilai Setoran terlalu besar' : 'Harga, syarat, atau hal lain'}
      </h3>
      {#if !isStore}
        <Pilihan
          label="Alasan"
          name="reason"
          options={optionsOf(CONSIGNOR_SETTLEMENT_REASONS)}
          bind:value={reason}
        />
      {/if}
      <IsianRupiah
        label={isStore ? 'Pengurangan yang diusulkan' : 'Tambahan yang diusulkan'}
        name="amount"
        bind:amount
        error={action.fields.amount}
      />
      <IsianPanjang
        label="Penjelasan"
        name="note"
        maxlength={1000}
        required
        bind:value={note}
        error={action.fields.note}
      />
      <div class="grid grid-cols-2 gap-3">
        <Tombol variant="garis" onclick={() => (isOpen = false)}>Batal</Tombol>
        <Tombol type="submit" variant="tolak" isBusy={action.isBusy}>Kirim sanggahan</Tombol>
      </div>
    </form>
  {/if}
</section>
