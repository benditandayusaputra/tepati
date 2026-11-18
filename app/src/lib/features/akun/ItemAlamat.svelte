<script lang="ts">
  import { isServerFailure, retryToast } from '#lib/domain/feedback.ts';
  import { toLocalWhatsApp } from '#lib/domain/phone.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { DeliveryAddress } from './addresses';

  interface Props {
    address: DeliveryAddress;
  }

  let { address }: Props = $props();
  const action = new ActionState();
  const toasts = useToasts();
  const confirmation = useConfirmation();

  async function askRemove() {
    const isConfirmed = await confirmation.ask({
      title: `Hapus alamat ${address.label}?`,
      message:
        'Alamat ini tidak lagi muncul saat memesan jastip. Pesanan yang sudah dibuat tetap memakai alamat yang tercatat di pesanan itu.',
      confirmLabel: 'Hapus alamat',
    });
    if (isConfirmed) await remove();
  }

  async function remove() {
    const isRemoved = await action.run({
      method: 'DELETE',
      path: `/auth/me/addresses/${address.id}`,
      onDone: () => {
        toasts.show({ tone: 'berhasil', message: 'Alamat dihapus.' });
      },
    });
    if (!isRemoved && isServerFailure(action)) {
      toasts.show(retryToast(action.error, () => void remove()));
    }
  }
</script>

<li class="flex flex-col gap-1 rounded-kontrol border-[1.5px] border-garis-tipis p-4">
  <p class="font-bold">{address.label}</p>
  <p>{address.recipient}, <span class="angka">{toLocalWhatsApp(address.phone)}</span></p>
  <p class="text-kecil text-tinta-redup">
    {address.address}, {address.city_name}{#if address.postal_code},
      <span class="angka">{address.postal_code}</span>{/if}
  </p>
  <Tombol
    class="mt-2 self-start"
    variant="tolak"
    isBusy={action.isBusy}
    onclick={() => void askRemove()}
  >
    Hapus alamat {address.label}
  </Tombol>
  {#if action.error && !isServerFailure(action)}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{action.error}</p>
  {/if}
</li>
