<script lang="ts">
  import { enhance } from '$app/forms';
  import { page } from '$app/state';
  import Captcha from '#lib/features/akun/Captcha.svelte';
  import { DEMO_PASSWORD, demoAccountOf } from '#lib/features/akun/demo.ts';
  import { PasskeyLoginState } from '#lib/features/akun/login.svelte.ts';
  import { forgetOfflineReads } from '#lib/features/pwa/pwa.svelte.ts';
  import { forgetConfirmationKey } from '#lib/offline/keys.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  let captchaToken = $state('');
  let isSubmitting = $state(false);
  let registerHref = $derived(`/daftar${page.url.search}`);
  let demo = $derived(demoAccountOf(page.url.searchParams.get('akun')));
  const passkey = new PasskeyLoginState(() => data.returnPath);

  $effect(() => {
    void forgetConfirmationKey();
    void forgetOfflineReads();
  });

  $effect(() => {
    void passkey.start();
    return () => passkey.stop();
  });
</script>

<svelte:head>
  <title>Masuk: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Masuk ke Tepati</h1>
<p class="mt-1.5 text-tinta-redup">Lanjutkan catatan titipan, setoran, dan pembukuan usaha Anda.</p>
{#if demo}
  <p role="status" class="mt-5 flex gap-2.5 rounded-kontrol bg-karbon-lembut p-3 text-kecil">
    <span class="text-karbon"><Ikon name="akun" size={20} /></span>
    Akun contoh sudah terisi. Data di akun contoh bukan data asli dan diatur ulang setiap malam.
  </p>
{/if}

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
    label="Email"
    name="email"
    type="email"
    autocomplete="username webauthn"
    required
    value={form?.values?.email ?? demo?.email ?? ''}
    error={form?.errors?.email}
  />
  <div class="flex flex-col gap-2">
    <Isian
      label="Kata sandi"
      name="password"
      type="password"
      autocomplete="current-password"
      required
      value={demo ? DEMO_PASSWORD : ''}
    />
    <a href="/lupa-sandi" class="self-end text-kecil font-semibold">Lupa kata sandi?</a>
  </div>
  <Captcha bind:token={captchaToken} />
  {#if form?.message}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{form.message}</p>
  {/if}
  <Tombol type="submit" class="w-full" isBusy={isSubmitting || !captchaToken}>
    {isSubmitting ? 'Memeriksa' : captchaToken ? 'Masuk' : 'Menyiapkan'}
  </Tombol>
</form>

{#if passkey.isSupported}
  <div class="my-6 flex items-center gap-3 text-kecil text-tinta-redup">
    <span class="h-px flex-1 bg-garis-tipis"></span>atau<span class="h-px flex-1 bg-garis-tipis"
    ></span>
  </div>
  <Tombol
    variant="garis"
    class="w-full"
    isBusy={passkey.isBusy}
    onclick={() => passkey.loginWithButton()}
  >
    <Ikon name="passkey" size={20} />Masuk dengan passkey
  </Tombol>
  {#if passkey.error}
    <p role="alert" class="mt-2 text-kecil font-semibold text-cap-merah">{passkey.error}</p>
  {/if}
{/if}

<p class="mt-8 text-center text-kecil text-tinta-redup">
  Belum punya akun? <a href={registerHref} class="font-semibold">Daftar</a>
</p>
