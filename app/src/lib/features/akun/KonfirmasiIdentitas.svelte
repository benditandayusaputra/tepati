<script lang="ts">
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import {
    confirmIdentityWithPasskey,
    confirmIdentityWithPassword,
    isPasskeySupported,
  } from './passkey';
  import type { Result } from './client';

  interface Props {
    isOpen: boolean;
    onConfirmed: () => void;
  }

  let { isOpen = $bindable(), onConfirmed }: Props = $props();
  let dialog: HTMLDialogElement | undefined = $state();
  let password = $state('');
  let error = $state('');
  let isBusy = $state(false);
  let canUsePasskey = $state(false);

  $effect(() => {
    canUsePasskey = isPasskeySupported();
    if (isOpen && !dialog?.open) dialog?.showModal();
    if (!isOpen && dialog?.open) dialog.close();
  });

  async function finish(attempt: Promise<Result<null>>) {
    isBusy = true;
    const result = await attempt;
    isBusy = false;
    if (!result.ok) {
      error = result.error.message;
      return;
    }
    password = '';
    error = '';
    isOpen = false;
    onConfirmed();
  }

  function submitPassword(event: SubmitEvent) {
    event.preventDefault();
    void finish(confirmIdentityWithPassword(password));
  }
</script>

<dialog
  bind:this={dialog}
  aria-labelledby="judul-konfirmasi"
  onclose={() => (isOpen = false)}
  class="m-auto w-[min(440px,calc(100vw-32px))] rounded-kartu bg-lembar p-6 text-tinta shadow-lembar backdrop:bg-tinta/40"
>
  <h2 id="judul-konfirmasi" class="text-judul-kartu font-bold">Konfirmasi identitas</h2>
  <p class="mt-1 text-kecil font-normal text-tinta-redup">
    Aksi ini penting. Konfirmasi berlaku 10 menit.
  </p>
  {#if canUsePasskey}
    <Tombol class="mt-5 w-full" {isBusy} onclick={() => finish(confirmIdentityWithPasskey())}>
      Konfirmasi dengan passkey
    </Tombol>
    <p class="mt-4 text-center text-kecil text-tinta-redup">atau dengan kata sandi</p>
  {/if}
  <form class="mt-3 flex flex-col gap-4" onsubmit={submitPassword}>
    <Isian
      label="Kata sandi"
      name="password"
      type="password"
      autocomplete="current-password"
      required
      bind:value={password}
    />
    {#if error}
      <p role="alert" class="text-kecil font-semibold text-cap-merah">{error}</p>
    {/if}
    <div class="grid grid-cols-2 gap-3">
      <Tombol variant="garis" onclick={() => (isOpen = false)}>Batal</Tombol>
      <Tombol type="submit" variant={canUsePasskey ? 'garis' : 'utama'} {isBusy}>Konfirmasi</Tombol>
    </div>
  </form>
</dialog>
