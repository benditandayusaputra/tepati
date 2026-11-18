<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PasskeySummary } from './types';

  interface Props {
    passkey: PasskeySummary;
    isBusy: boolean;
    onRename: (name: string) => Promise<unknown>;
    onDelete: () => Promise<unknown>;
  }

  let { passkey, isBusy, onRename, onDelete }: Props = $props();
  let isRenaming = $state(false);
  const confirmation = useConfirmation();
  let draftName = $state('');

  function startRename() {
    draftName = passkey.name;
    isRenaming = true;
  }

  async function saveName(event: SubmitEvent) {
    event.preventDefault();
    await onRename(draftName);
    isRenaming = false;
  }

  async function askDelete() {
    const isConfirmed = await confirmation.ask({
      title: `Hapus passkey ${passkey.name}?`,
      message:
        'Passkey ini tidak bisa dipakai lagi untuk masuk dan konfirmasi identitas. Bila ini passkey terakhir, konfirmasi berikutnya memakai kata sandi.',
      confirmLabel: 'Hapus passkey',
    });
    if (isConfirmed) await onDelete();
  }
</script>

<li class="flex flex-col gap-3 rounded-kontrol bg-lembar p-4">
  <div class="flex items-start justify-between gap-3">
    <div class="min-w-0">
      <h3 class="text-isi font-bold">{passkey.name}</h3>
      <p class="mt-0.5 text-kecil font-normal text-tinta-redup">
        Dibuat {formatDate(passkey.createdAt)}.
        {passkey.lastUsedAt
          ? `Terakhir dipakai ${formatDate(passkey.lastUsedAt)}.`
          : 'Belum pernah dipakai.'}
        {passkey.isSynced ? 'Tersinkron ke akun perangkat.' : 'Terikat pada perangkat ini.'}
      </p>
    </div>
    {#if passkey.isSuspended}
      <Cap text="NONAKTIF" label="Status: nonaktif" color="merah" />
    {/if}
  </div>
  {#if isRenaming}
    <form class="flex flex-col gap-3" onsubmit={saveName}>
      <Isian label="Nama passkey" name="name" maxlength={40} required bind:value={draftName} />
      <div class="flex gap-3">
        <Tombol type="submit" {isBusy}>Simpan nama</Tombol>
        <Tombol variant="garis" onclick={() => (isRenaming = false)}>Batal</Tombol>
      </div>
    </form>
  {:else}
    <div class="flex flex-wrap gap-3">
      <Tombol variant="garis" onclick={startRename}>Ganti nama {passkey.name}</Tombol>
      <Tombol variant="tolak" {isBusy} onclick={() => void askDelete()}>
        Hapus {passkey.name}
      </Tombol>
    </div>
  {/if}
</li>
