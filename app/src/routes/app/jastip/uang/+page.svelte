<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { heldTable, paymentTable, pendingFigures } from '#lib/features/jastip/uang.ts';
  import UangPerluDikerjakan from '#lib/features/jastip/UangPerluDikerjakan.svelte';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import TungguMuat from '#lib/ui/TungguMuat.svelte';
  import type { KpiTone } from '#lib/ui/types.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const FROZEN =
    'Ada pengembalian dana lewat tempo. Semua sesi dibekukan sampai pengembalian dikonfirmasi.';

  function refundTone(count: number, overdue: number): KpiTone {
    if (overdue > 0) return 'bahaya';
    return count > 0 ? 'peringatan' : 'umum';
  }
</script>

<svelte:head>
  <title>Uang jastip: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Uang jastip"
  icon="dompet"
  illustration="IL-12"
  tone="jastip"
  description="Uang pemesan yang Anda pegang, yang menunggu konfirmasi, dan yang wajib dikembalikan."
/>

<div class="mt-6 flex flex-col gap-6">
  <TungguMuat data={data.page} label="Memuat uang" shape="kpi">
    {#snippet children({ summary, money })}
      {@const pending = pendingFigures(money)}
      {@const refunds = summary.refunds}
      {@const history = paymentTable(money.payments, data.timezone)}
      {@const held = heldTable(money.held_orders)}
      {#if summary.is_frozen}<p role="alert" class="font-semibold text-cap-merah">{FROZEN}</p>{/if}
      <dl class="grid grid-cols-2 gap-2.5 desktop:grid-cols-4">
        <KartuKpi
          label="Dana titipan"
          value={formatRupiah(summary.trust_held)}
          caption="Batas {formatRupiah(summary.trust_limit)}"
          tone={summary.is_frozen ? 'bahaya' : 'umum'}
        />
        <KartuKpi
          label="Wajib dikembalikan"
          value={formatRupiah(refunds.amount)}
          caption="{refunds.count} pesanan, {refunds.overdue_count} lewat tempo"
          tone={refundTone(refunds.count, refunds.overdue_count)}
        />
        <KartuKpi
          label="Menunggu konfirmasi"
          value={formatRupiah(pending.amount)}
          caption="{pending.count} pembayaran"
          tone={pending.count > 0 ? 'peringatan' : 'umum'}
        />
        <KartuKpi
          label="Uang diterima 30 hari"
          value={formatRupiah(summary.money_received)}
          caption="Upah jasa {formatRupiah(summary.fee_earned)}"
        />
      </dl>
      <UangPerluDikerjakan {money} timezone={data.timezone} />
      <section aria-labelledby="dana-per-pesanan" class="flex flex-col gap-3">
        <h2 id="dana-per-pesanan" class="text-judul-kartu font-bold">Dana titipan per pesanan</h2>
        <Tabel
          caption="Pesanan yang memakai dana titipan"
          columns={held.columns}
          rows={held.rows}
          initialSort={{ key: 'dipakai', direction: 'descending' }}
          emptyMessage="Belum ada uang pemesan yang Anda pegang."
        />
      </section>
      <section aria-labelledby="riwayat-uang" class="flex flex-col gap-3">
        <h2 id="riwayat-uang" class="text-judul-kartu font-bold">Riwayat uang</h2>
        <Tabel
          caption="Riwayat uang pesanan"
          columns={history.columns}
          rows={history.rows}
          isSearchable
          searchLabel="Cari pesanan atau pemesan"
          initialSort={{ key: 'tanggal', direction: 'descending' }}
          emptyMessage="Belum ada uang masuk dari pemesan."
        />
      </section>
      <Tombol variant="garis" class="w-fit" href="/app/buku">Lihat jurnal di Buku</Tombol>
    {/snippet}
  </TungguMuat>
</div>
