<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import CatatBelanja from './CatatBelanja.svelte';
  import { LINE_STATUS } from './labels';
  import type { JastipOrder, OrderLine } from './types';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();
  const action = new ActionState();
  const toasts = useToasts();
  const CANCELLABLE_ORDER = new Set(['AGREED', 'ACTIVE']);
  let canShop = $derived(!order.is_buyer && order.status === 'ACTIVE');
  let canCancelLine = $derived(order.is_buyer && CANCELLABLE_ORDER.has(order.status));

  function decide(lineID: string, verb: 'approve' | 'decline') {
    void action.run({
      method: 'POST',
      path: `/jastip/lines/${lineID}/${verb}`,
      success: verb === 'approve' ? 'Barang disetujui.' : 'Barang ditolak.',
    });
  }

  const confirmation = useConfirmation();

  async function cancelLine(line: OrderLine) {
    const isConfirmed = await confirmation.ask({
      title: `Batalkan ${line.name}?`,
      message: 'Barang ini dikeluarkan dari pesanan dan tidak dibelanjakan.',
      confirmLabel: `Batalkan ${line.name}`,
      cancelLabel: 'Kembali',
    });
    if (!isConfirmed) return;
    void action.run({
      method: 'POST',
      path: `/jastip/lines/${line.id}/cancel`,
      onDone: () => {
        toasts.show({ tone: 'berhasil', message: `${line.name} dibatalkan dari pesanan.` });
      },
    });
  }
</script>

<section aria-labelledby="barang-pesanan" class="flex flex-col gap-3 rounded-kartu bg-lembar p-5">
  <h2 id="barang-pesanan" class="text-judul-kartu font-bold">Barang</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#each order.lines as line (line.id)}
    <article aria-label={line.name} class="flex flex-col gap-1">
      <h3 class="font-bold">{line.name} x{line.qty}</h3>
      <p class="text-kecil angka">
        Perkiraan {formatRupiah(line.estimate)}, batas {formatRupiah(line.cap)} per unit.
      </p>
      <p class="text-kecil">
        <span>{LINE_STATUS[line.status] ?? line.status}</span>{#if line.status === 'BOUGHT'}<span
            class="angka">, struk {formatRupiah(line.line_total)}</span
          >{/if}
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
      {#if canCancelLine && line.status === 'PENDING'}
        <Tombol variant="garis" class="w-fit" onclick={() => void cancelLine(line)}
          >Batalkan {line.name}</Tombol
        >
      {/if}
      {#if canShop && line.status === 'PENDING'}
        <CatatBelanja
          lineID={line.id}
          lineQty={line.qty}
          subject={line.name}
          orderNumber={order.number}
          timezone={order.session.timezone}
        />
      {/if}
    </article>
  {/each}
</section>

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
