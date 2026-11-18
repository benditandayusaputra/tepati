<script lang="ts">
  import { enhance } from '$app/forms';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { form }: PageProps = $props();
  let isSubmitting = $state(false);
</script>

<svelte:head>
  <title>Ganti email: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Ganti email</h1>

{#if form && 'email' in form}
  <p role="status" class="mt-4">Email akun Anda sekarang {form.email}.</p>
  <p class="mt-1 text-tinta-redup">Masuk dengan email ini mulai sekarang.</p>
  <Tombol href="/app/pengaturan" class="mt-6">Buka pengaturan</Tombol>
{:else}
  <p class="mt-1 text-tinta-redup">
    Tekan tombol di bawah untuk memakai email ini sebagai email akun Tepati Anda.
  </p>
  <form
    method="POST"
    class="mt-6 flex flex-col gap-4"
    use:enhance={() => {
      isSubmitting = true;
      return async ({ update }) => {
        await update();
        isSubmitting = false;
      };
    }}
  >
    {#if form?.message}
      <p role="alert" class="text-kecil font-semibold text-cap-merah">{form.message}</p>
      <Tombol variant="garis" href="/app/pengaturan">Minta tautan baru</Tombol>
    {/if}
    <Tombol type="submit" isBusy={isSubmitting}>Pakai email ini</Tombol>
  </form>
{/if}
