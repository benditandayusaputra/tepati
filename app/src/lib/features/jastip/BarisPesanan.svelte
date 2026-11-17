<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import CatatBelanja from './CatatBelanja.svelte';
  import { LINE_STATUS } from './labels';
  import type { JastipOrder } from './types';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();
  const action = new ActionState();
  let canShop = $derived(!order.is_buyer && order.status === 'ACTIVE');

  function decide(lineID: string, verb: 'approve' | 'decline') {
    void action.run({ method: 'POST', path: `/jastip/lines/${lineID}/${verb}` });
  }
</script>

<section
  aria-labelledby="barang-pesanan"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="barang-pesanan" class="text-judul-kartu font-bold">Barang</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#each order.lines as line (line.id)}
    <article aria-label={line.name} class="flex flex-col gap-1">
      <h3 class="font-bold">{line.name} x{line.qty}</h3>
      <p class="text-kecil">
        Perkiraan {formatRupiah(line.estimate)}, batas {formatRupiah(line.cap)} per unit.
        {LINE_STATUS[line.status] ?? line.status}{line.status === 'BOUGHT'
          ? `, struk ${formatRupiah(line.line_total)}`
          : ''}
      </p>
      {#if line.status === 'AWAITING_APPROVAL' && line.approval_total !== null}
        <p class="text-kecil font-semibold text-cap-merah">
          Struk {formatRupiah(line.approval_total)} di atas batas. Jawab sebelum
          {formatDateTimeInZone(line.approval_due_at ?? '', order.session.timezone)}, diam berarti
          ditolak.
        </p>
        {#if order.is_buyer}
          <div class="flex flex-wrap gap-2">
            <Tombol onclick={() => decide(line.id, 'approve')}>Setujui {line.name}</Tombol>
            <Tombol variant="tolak" onclick={() => decide(line.id, 'decline')}
              >Tolak {line.name}</Tombol
            >
          </div>
        {/if}
      {/if}
      {#if canShop && line.status === 'PENDING'}
        <CatatBelanja {order} {line} />
      {/if}
    </article>
  {/each}
</section>

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
