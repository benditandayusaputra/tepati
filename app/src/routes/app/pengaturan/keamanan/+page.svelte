<script lang="ts">
  import FormKataSandi from '#lib/features/akun/FormKataSandi.svelte';
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import { LOGOUT_EVERYWHERE_PROMPT } from '#lib/features/akun/logout.ts';
  import PasskeyItem from '#lib/features/akun/PasskeyItem.svelte';
  import { isPasskeySupported } from '#lib/features/akun/passkey.ts';
  import { SecurityState } from '#lib/features/akun/security.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  const security = new SecurityState();
  const confirmation = useConfirmation();
  let newName = $state('');
  let isSupported = $derived(isPasskeySupported());

  async function addPasskey(event: SubmitEvent) {
    event.preventDefault();
    if (await security.addPasskey(newName)) newName = '';
  }
</script>

<svelte:head>
  <title>Keamanan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Keamanan</h1>
<p class="mt-1 text-tinta-redup">Kata sandi, passkey, dan perangkat yang masuk ke akun Anda.</p>

{#if security.error}
  <p
    role="alert"
    class="mt-3 rounded-kontrol bg-salinan-jual px-4 py-3 font-semibold text-cap-merah"
  >
    {security.error}
  </p>
{/if}

<div class="mt-6 grid grid-cols-[minmax(0,1fr)] items-start gap-5 laptop:grid-cols-2">
  <div class="flex min-w-0 flex-col gap-5">
    <FormKataSandi isDemo={data.user.isDemo} failure={form?.section === 'password' ? form : null} />
    <section aria-labelledby="sesi" class="rounded-kartu bg-lembar p-5">
      <h2 id="sesi" class="text-judul-kartu font-bold">Sesi</h2>
      <p class="mt-1 max-w-[60ch] text-tinta-redup">
        Keluar dari semua perangkat bila HP hilang atau Anda masuk di perangkat orang lain.
      </p>
      <form
        method="POST"
        action="?/logoutEverywhere"
        class="mt-4"
        onsubmit={confirmation.submitAfterConfirm(LOGOUT_EVERYWHERE_PROMPT)}
      >
        <Tombol type="submit" variant="tolak">Keluar dari semua perangkat</Tombol>
      </form>
    </section>
  </div>

  <section
    aria-labelledby="passkey"
    class="flex min-w-0 flex-col gap-4 rounded-kartu bg-lembar p-5"
  >
    <div>
      <h2 id="passkey" class="text-judul-kartu font-bold">Passkey</h2>
      <p class="mt-1 max-w-[60ch] text-tinta-redup">
        Passkey memakai sidik jari, wajah, atau PIN perangkat untuk masuk dan menandatangani
        dokumen. Kata sandi tetap ada untuk pemulihan.
      </p>
    </div>

    {#if data.passkeys.length > 0}
      <ul class="grid grid-cols-[minmax(0,1fr)] gap-3">
        {#each data.passkeys as passkey (passkey.id)}
          <PasskeyItem
            {passkey}
            isBusy={security.isBusy}
            onRename={(name) => security.renamePasskey(passkey.id, name)}
            onDelete={() => security.deletePasskey(passkey.id)}
          />
        {/each}
      </ul>
    {:else}
      <KeadaanKosong icon="passkey" message="Belum ada passkey di akun ini." />
    {/if}

    {#if isSupported}
      <form class="flex max-w-[480px] flex-col gap-3" onsubmit={addPasskey}>
        <Isian
          label="Nama passkey baru"
          name="name"
          maxlength={40}
          hint="Misalnya HP Android Anton. Kosongkan untuk memakai nama perangkat."
          bind:value={newName}
        />
        <Tombol type="submit" class="self-start" isBusy={security.isBusy}>Tambah passkey</Tombol>
      </form>
    {:else}
      <p class="rounded-kontrol bg-kanvas p-4 font-semibold">
        Perangkat ini belum mendukung passkey.
      </p>
    {/if}
  </section>
</div>

<KonfirmasiIdentitas
  bind:isOpen={security.needsStepUp}
  onConfirmed={() => security.resumeAfterStepUp()}
/>
