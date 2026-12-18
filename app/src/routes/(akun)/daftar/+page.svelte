<script lang="ts">
  import { enhance } from '$app/forms';
  import { page } from '$app/state';
  import Captcha from '#lib/features/akun/Captcha.svelte';
  import Centang from '#lib/ui/Centang.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { form }: PageProps = $props();
  let captchaToken = $state('');
  let isSubmitting = $state(false);
  let loginHref = $derived(`/masuk${page.url.search}`);
</script>

<svelte:head>
  <title>Daftar: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Buat akun Tepati</h1>
<p class="mt-1.5 text-tinta-redup">Gratis untuk UMKM. Cukup isi empat data di bawah.</p>

<form
  method="POST"
  class="mt-7 flex flex-col gap-4"
  use:enhance={() => {
    isSubmitting = true;
    return async ({ update }) => {
      await update({ reset: false });
      isSubmitting = false;
    };
  }}
>
  <Isian
    label="Nama lengkap"
    name="full_name"
    autocomplete="name"
    required
    value={form?.values?.full_name ?? ''}
    error={form?.errors?.full_name}
  />
  <Isian
    label="Email"
    name="email"
    type="email"
    autocomplete="email"
    required
    value={form?.values?.email ?? ''}
    error={form?.errors?.email}
  />
  <Isian
    label="Kata sandi"
    name="password"
    type="password"
    autocomplete="new-password"
    required
    minlength={10}
    hint="Paling sedikit 10 karakter. Hindari kata sandi yang umum."
    error={form?.errors?.password}
  />
  <Isian
    label="Nomor WhatsApp"
    name="whatsapp"
    type="tel"
    inputmode="tel"
    autocomplete="tel"
    required
    value={form?.values?.whatsapp ?? ''}
    error={form?.errors?.whatsapp}
  />
  <Centang name="accepts_terms" error={form?.errors?.accepts_terms}>
    Saya menyetujui <a href="/ketentuan" target="_blank">Ketentuan</a> dan
    <a href="/privasi" target="_blank">Kebijakan Privasi</a> Tepati.
  </Centang>
  <Captcha bind:token={captchaToken} />
  {#if form?.message}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{form.message}</p>
  {/if}
  <Tombol type="submit" class="w-full" isBusy={isSubmitting || !captchaToken}>
    {isSubmitting ? 'Menyimpan' : captchaToken ? 'Daftar' : 'Menyiapkan'}
  </Tombol>
</form>

<p class="mt-8 text-center text-kecil text-tinta-redup">
  Sudah punya akun? <a href={loginHref} class="font-semibold">Masuk</a>
</p>
