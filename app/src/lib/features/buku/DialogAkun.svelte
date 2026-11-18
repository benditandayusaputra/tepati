<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Account } from './types';

  interface Props {
    account: Account;
    isOpen: boolean;
    onDone: (message: string) => void;
  }

  const NAME_MAX = 80;

  let { account, isOpen = $bindable(), onDone }: Props = $props();
  const action = new ActionState();
  let name = $derived(account.name);
  let path = $derived(`/ledger/accounts/${encodeURIComponent(account.code)}`);

  async function send(request: { method: 'POST' | 'PUT'; suffix: string; message: string }) {
    const isDone = await action.run({
      method: request.method,
      path: `${path}${request.suffix}`,
      body: request.method === 'PUT' ? { name } : undefined,
    });
    if (!isDone) return;
    isOpen = false;
    onDone(request.message);
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    void send({ method: 'PUT', suffix: '', message: `Nama akun ${account.code} disimpan.` });
  }
</script>

<Dialog title="Ubah akun {account.code}" bind:isOpen>
  <form id="ubah-akun" class="mt-4 flex flex-col gap-4" onsubmit={save}>
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    <Isian
      label="Nama tampilan"
      name="name"
      required
      maxlength={NAME_MAX}
      error={action.fields.name}
      bind:value={name}
    />
    {#if account.is_system}
      <p class="text-kecil text-tinta-redup">
        Nama bawaan: {account.default_name}. Akun bawaan tidak bisa dinonaktifkan.
      </p>
    {:else if !account.is_active}
      <Tombol
        variant="garis"
        isBusy={action.isBusy}
        onclick={() =>
          send({ method: 'POST', suffix: '/activate', message: `${account.name} aktif lagi.` })}
      >
        Aktifkan lagi
      </Tombol>
    {:else if account.can_deactivate}
      <Tombol
        variant="garis"
        isBusy={action.isBusy}
        onclick={() =>
          send({
            method: 'POST',
            suffix: '/deactivate',
            message: `${account.name} dinonaktifkan.`,
          })}
      >
        Nonaktifkan subakun
      </Tombol>
    {:else}
      <p class="text-kecil text-tinta-redup">Nonaktifkan bisa setelah saldo Rp0.</p>
    {/if}
  </form>
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isOpen = false)}>Batal</Tombol>
    <Tombol type="submit" form="ubah-akun" isBusy={action.isBusy}>Simpan nama</Tombol>
  {/snippet}
</Dialog>
