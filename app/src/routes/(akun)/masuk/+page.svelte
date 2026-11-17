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
{#if demo}
  <p role="status" class="mt-3 rounded-kontrol bg-karbon-lembut p-3 text-kecil">
    Akun contoh sudah terisi. Data di akun contoh bukan data asli dan diatur ulang setiap malam.
  </p>
{/if}

{#if passkey.isSupported}
  <Tombol class="mt-6 w-full" isBusy={passkey.isBusy} onclick={() => passkey.loginWithButton()}>
    <Ikon name="passkey" size={20} />Masuk dengan passkey
  </Tombol>
  {#if passkey.error}
    <p role="alert" class="mt-2 text-kecil font-semibold text-cap-merah">{passkey.error}</p>
  {/if}
  <p class="mt-5 text-center text-kecil text-tinta-redup">atau dengan email dan kata sandi</p>
{/if}

<form
  method="POST"
  class="mt-4 flex flex-col gap-4"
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
  <Isian
    label="Kata sandi"
    name="password"
    type="password"
    autocomplete="current-password"
    required
    value={demo ? DEMO_PASSWORD : ''}
  />
  <Captcha bind:token={captchaToken} />
  {#if form?.message}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{form.message}</p>
  {/if}
  <Tombol
    type="submit"
    variant={passkey.isSupported ? 'garis' : 'utama'}
    isBusy={isSubmitting}
    disabled={!captchaToken}
  >
    {isSubmitting ? 'Memeriksa' : 'Masuk'}
  </Tombol>
</form>

<div class="mt-6 flex flex-wrap justify-between gap-3 text-kecil">
  <a href="/lupa-sandi">Lupa kata sandi?</a>
  <span class="text-tinta-redup">Belum punya akun? <a href={registerHref}>Daftar</a></span>
</div>
