<script lang="ts">
  import { enhance } from '$app/forms';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { form }: PageProps = $props();
  let isSubmitting = $state(false);
</script>

<svelte:head>
  <title>Kata sandi baru: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Buat kata sandi baru</h1>

{#if form && 'isChanged' in form}
  <p role="status" class="mt-4">Kata sandi diganti. Semua sesi di perangkat lain sudah diakhiri.</p>
  <Tombol href="/masuk" class="mt-6">Masuk</Tombol>
{:else}
  <form
    method="POST"
    class="mt-6 flex flex-col gap-4"
    use:enhance={() => {
      isSubmitting = true;
      return async ({ update }) => {
        await update({ reset: false });
        isSubmitting = false;
      };
    }}
  >
    <Isian
      label="Kata sandi baru"
      name="password"
      type="password"
      autocomplete="new-password"
      required
      minlength={10}
      hint="Paling sedikit 10 karakter. Hindari kata sandi yang umum."
      error={form?.errors?.password}
    />
    {#if form?.message}
      <p role="alert" class="text-kecil font-semibold text-cap-merah">{form.message}</p>
    {/if}
    <Tombol type="submit" isBusy={isSubmitting}>Simpan kata sandi</Tombol>
  </form>
{/if}
