<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import DaftarCatatan from '#lib/features/titip/DaftarCatatan.svelte';
  import { SETTLEMENT_STATUS } from '#lib/features/titip/labels.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let entries = $derived(
    data.settlements.map((settlement) => ({
      id: settlement.id,
      href: `/app/setoran/${settlement.id}`,
      title: `${settlement.partner_name}, ${formatRupiah(settlement.amount_due)}`,
      number: settlement.number,
      detail:
        SETTLEMENT_STATUS[settlement.status] + (settlement.is_overdue ? ', lewat jatuh tempo' : ''),
      at: settlement.issued_at,
    })),
  );
</script>

<svelte:head>
  <title>Setoran: Tepati</title>
</svelte:head>

<h1 class="mb-6 text-judul font-extrabold">Setoran</h1>
<DaftarCatatan {entries} icon="dompet" emptyText="Belum ada Setoran." />
