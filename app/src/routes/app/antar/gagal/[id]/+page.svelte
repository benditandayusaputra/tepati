<script lang="ts">
  import { goto } from '$app/navigation';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { FAILED_REASONS, FAILED_STATUS, OBJECTION_REASONS } from '#lib/features/antar/labels.ts';
  import DaftarSanggahan from '#lib/features/sanggahan/DaftarSanggahan.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let failed = $derived(data.failed);
  const action = new ActionState();
  let reason = $state('WAS_OPEN');
  let note = $state('');

  function object(event: SubmitEvent) {
    event.preventDefault();
    void action.run<{ id: string }>({
      method: 'POST',
      path: `/failed-deliveries/${failed.id}/object`,
      body: { reason, note, evidence_file_ids: [] },
      onDone: (dispute) => goto(`/app/sanggahan/${dispute.id}`),
    });
  }
</script>

<svelte:head>
  <title>Antar gagal: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">
  Antar gagal {failed.consignor_name} di {failed.store_name}
</h1>
<p class="mt-1 text-tinta-redup">{FAILED_STATUS[failed.status] ?? failed.status}</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <section aria-labelledby="rincian-gagal" class="rounded-kartu bg-lembar p-5 shadow-lembar">
    <h2 id="rincian-gagal" class="text-judul-kartu font-bold">Rincian</h2>
    <p class="mt-2 text-kecil">{FAILED_REASONS[failed.reason] ?? failed.reason}</p>
    <p class="text-kecil">
      Dicatat {formatDateTimeInZone(failed.recorded_at, failed.store_timezone)}
    </p>
    <p class="text-kecil font-semibold">
      Biaya antar gagal {formatRupiah(failed.fee_amount)}
    </p>
    <img
      src="/api/files/{failed.photo_file_id}"
      alt="Foto antar gagal di lokasi"
      class="mt-3 size-40 rounded-kontrol object-cover"
    />
  </section>
  <div class="flex flex-col gap-4">
    {#if failed.can_object}
      <form class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar" onsubmit={object}>
        <h2 class="text-judul-kartu font-bold">Tolak catatan ini</h2>
        {#if action.error}<p role="alert" class="font-semibold text-cap-merah">
            {action.error}
          </p>{/if}
        <Pilihan
          label="Alasan"
          name="reason"
          options={optionsOf(OBJECTION_REASONS)}
          bind:value={reason}
        />
        <IsianPanjang
          label="Catatan"
          name="note"
          maxlength={1000}
          required
          bind:value={note}
          error={action.fields.note}
        />
        <Tombol type="submit" variant="tolak" isBusy={action.isBusy}>Kirim penolakan</Tombol>
      </form>
    {/if}
    {#if data.disputes.length > 0}<DaftarSanggahan disputes={data.disputes} />{/if}
  </div>
</div>
