<script lang="ts">
  import { enhance } from '$app/forms';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { form }: PageProps = $props();
  let isSubmitting = $state(false);
</script>

<svelte:head>
  <title>Verifikasi email: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Verifikasi email</h1>

{#if form && 'isVerified' in form}
  <p role="status" class="mt-4">Email Anda sudah terverifikasi. Semua fitur sudah bisa dipakai.</p>
  <Tombol href="/app" class="mt-6">Buka beranda</Tombol>
{:else}
  <p class="mt-1 text-tinta-redup">Tekan tombol di bawah untuk memastikan email ini milik Anda.</p>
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
    {/if}
    <Tombol type="submit" isBusy={isSubmitting}>Verifikasi email</Tombol>
  </form>
{/if}
