<script lang="ts">
  import { isServerFailure, retryToast } from '#lib/domain/feedback.ts';
  import { toLocalWhatsApp } from '#lib/domain/phone.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { DeliveryAddress } from './addresses';

  interface Props {
    address: DeliveryAddress;
  }

  let { address }: Props = $props();
  const action = new ActionState();
  const toasts = useToasts();
  let isConfirming = $state(false);

  async function remove() {
    isConfirming = false;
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
    onclick={() => (isConfirming = true)}
  >
    Hapus alamat {address.label}
  </Tombol>
  {#if action.error && !isServerFailure(action)}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{action.error}</p>
  {/if}
  <Dialog title="Hapus alamat {address.label}?" bind:isOpen={isConfirming}>
    <p class="mt-2">
      Alamat ini tidak lagi muncul saat memesan jastip. Pesanan yang sudah dibuat tetap memakai
      alamat yang tercatat di pesanan itu.
    </p>
    {#snippet actions()}
      <Tombol variant="garis" onclick={() => (isConfirming = false)}>Batal</Tombol>
      <Tombol variant="tolak" onclick={() => void remove()}>Hapus alamat</Tombol>
    {/snippet}
  </Dialog>
</li>
