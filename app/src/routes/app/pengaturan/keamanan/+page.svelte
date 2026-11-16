<script lang="ts">
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import PasskeyItem from '#lib/features/akun/PasskeyItem.svelte';
  import { isPasskeySupported } from '#lib/features/akun/passkey.ts';
  import { SecurityState } from '#lib/features/akun/security.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const security = new SecurityState();
  let newName = $state('');
  let isSupported = $derived(isPasskeySupported());

  async function addPasskey(event: SubmitEvent) {
    event.preventDefault();
    await security.addPasskey(newName);
    if (security.message) newName = '';
  }
</script>

<svelte:head>
  <title>Keamanan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Keamanan</h1>

{#if security.message}
  <p
    role="status"
    class="mt-3 rounded-kontrol bg-hijau-lembut px-4 py-3 font-semibold text-cap-hijau"
  >
    {security.message}
  </p>
{/if}
{#if security.error}
  <p
    role="alert"
    class="mt-3 rounded-kontrol bg-salinan-jual px-4 py-3 font-semibold text-cap-merah"
  >
    {security.error}
  </p>
{/if}

<section aria-labelledby="passkey" class="mt-6">
  <h2 id="passkey" class="text-judul-kartu font-bold">Passkey</h2>
  <p class="mt-1 max-w-[60ch] text-tinta-redup">
    Passkey memakai sidik jari, wajah, atau PIN perangkat untuk masuk dan menandatangani dokumen.
    Kata sandi tetap ada untuk pemulihan.
  </p>

  {#if data.passkeys.length > 0}
    <ul class="mt-4 grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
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
    <p class="mt-4 rounded-kontrol bg-lembar p-4 text-tinta-redup">
      Belum ada passkey di akun ini.
    </p>
  {/if}

  {#if isSupported}
    <form class="mt-5 flex max-w-[480px] flex-col gap-3" onsubmit={addPasskey}>
      <Isian
        label="Nama passkey baru"
        name="name"
        maxlength={40}
        hint="Misalnya HP Android Anton. Kosongkan untuk memakai nama perangkat."
        bind:value={newName}
      />
      <Tombol type="submit" isBusy={security.isBusy}>Tambah passkey</Tombol>
    </form>
  {:else}
    <p class="mt-5 rounded-kontrol bg-lembar p-4 font-semibold">
      Perangkat ini belum mendukung passkey.
    </p>
  {/if}
</section>

<section aria-labelledby="sesi" class="mt-8">
  <h2 id="sesi" class="text-judul-kartu font-bold">Sesi</h2>
  <p class="mt-1 max-w-[60ch] text-tinta-redup">
    Keluar dari semua perangkat bila HP hilang atau Anda masuk di perangkat orang lain.
  </p>
  <form method="POST" action="?/logoutEverywhere" class="mt-4">
    <Tombol type="submit" variant="tolak">Keluar dari semua perangkat</Tombol>
  </form>
</section>

<KonfirmasiIdentitas
  bind:isOpen={security.needsStepUp}
  onConfirmed={() => security.resumeAfterStepUp()}
/>
