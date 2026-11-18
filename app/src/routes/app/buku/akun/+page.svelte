<script lang="ts">
  import DaftarAkun from '#lib/features/buku/DaftarAkun.svelte';
  import DialogAkun from '#lib/features/buku/DialogAkun.svelte';
  import DialogSubakun from '#lib/features/buku/DialogSubakun.svelte';
  import { parentOptions } from '#lib/features/buku/akun.ts';
  import type { Account } from '#lib/features/buku/types.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let selected = $state<Account | null>(null);
  let isEditing = $state(false);
  let isAdding = $state(false);
  let message = $state('');

  function edit(account: Account) {
    selected = account;
    message = '';
    isEditing = true;
  }

  function done(text: string) {
    message = text;
  }
</script>

<svelte:head>
  <title>Bagan akun: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Bagan akun</h1>
  <Tombol onclick={() => (isAdding = true)}>Tambah subakun</Tombol>
</div>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Akun bawaan mengikuti SAK EMKM. Tambahkan subakun, misalnya rekening bank atau dompet digital
  sendiri, dan ganti nama tampilan bila perlu.
</p>
<p role="status" class="mt-3 font-semibold">{message}</p>

<DaftarAkun accounts={data.accounts} onEdit={edit} />

{#if selected}
  {#key selected.code}
    <DialogAkun account={selected} bind:isOpen={isEditing} onDone={done} />
  {/key}
{/if}
<DialogSubakun parents={parentOptions(data.accounts)} bind:isOpen={isAdding} onDone={done} />
