<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { AccountOption } from './akun';

  interface Props {
    parents: AccountOption[];
    isOpen: boolean;
    onDone: (message: string) => void;
  }

  const NAME_MAX = 80;

  let { parents, isOpen = $bindable(), onDone }: Props = $props();
  const action = new ActionState();
  let parentCode = $state('');
  let name = $state('');

  async function save(event: SubmitEvent) {
    event.preventDefault();
    let created = '';
    const isDone = await action.run<{ code: string }>({
      method: 'POST',
      path: '/ledger/accounts',
      body: { parent_code: parentCode, name },
      onDone: (result) => {
        created = result.code;
      },
    });
    if (!isDone) return;
    isOpen = false;
    name = '';
    onDone(`Subakun ${created} ditambahkan.`);
  }
</script>

<Dialog title="Tambah subakun" bind:isOpen>
  <form id="tambah-subakun" class="mt-4 flex flex-col gap-4" onsubmit={save}>
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    <Pilihan
      label="Akun induk"
      name="parent_code"
      placeholder="Pilih akun induk"
      required
      options={parents}
      error={action.fields.account}
      bind:value={parentCode}
    />
    <Isian
      label="Nama subakun"
      name="name"
      required
      maxlength={NAME_MAX}
      hint="Contoh: BCA usaha, GoPay, Kas laci."
      error={action.fields.name}
      bind:value={name}
    />
  </form>
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isOpen = false)}>Batal</Tombol>
    <Tombol type="submit" form="tambah-subakun" isBusy={action.isBusy}>Simpan subakun</Tombol>
  {/snippet}
</Dialog>
