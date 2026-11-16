<script lang="ts">
  import { enhance } from '$app/forms';
  import Captcha from '#lib/features/akun/Captcha.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { form }: PageProps = $props();
  let captchaToken = $state('');
  let isSubmitting = $state(false);
</script>

<svelte:head>
  <title>Lupa kata sandi: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Atur ulang kata sandi</h1>

{#if form && 'isSent' in form}
  <p role="status" class="mt-4">
    Bila {form.email} terdaftar, tautan atur ulang sudah kami kirim. Tautan berlaku 30 menit.
  </p>
  <p class="mt-6 text-kecil"><a href="/masuk">Kembali ke halaman masuk</a></p>
{:else}
  <p class="mt-1 text-tinta-redup">
    Kami kirim tautan untuk membuat kata sandi baru ke email Anda.
  </p>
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
      label="Email"
      name="email"
      type="email"
      autocomplete="email"
      required
      value={form?.values?.email ?? ''}
      error={form?.errors?.email}
    />
    <Captcha bind:token={captchaToken} />
    {#if form?.message}
      <p role="alert" class="text-kecil font-semibold text-cap-merah">{form.message}</p>
    {/if}
    <Tombol type="submit" isBusy={isSubmitting} disabled={!captchaToken}>Kirim tautan</Tombol>
  </form>
{/if}
