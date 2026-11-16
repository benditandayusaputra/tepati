<script lang="ts">
  import { enhance } from '$app/forms';
  import Captcha from '#lib/features/akun/Captcha.svelte';
  import KotakTugas from '#lib/features/tugas/KotakTugas.svelte';
  import JalanPintas from '#lib/features/tugas/JalanPintas.svelte';
  import KartuUsaha from '#lib/features/usaha/KartuUsaha.svelte';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  let captchaToken = $state('');
</script>

<svelte:head>
  <title>Beranda: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Halo, {data.user.fullName}</h1>

{#if data.organization}
  <section aria-labelledby="kotak-tugas" class="mt-5">
    <div class="mb-3 flex items-center justify-between gap-3">
      <h2 id="kotak-tugas" class="text-judul-kartu font-bold">Kotak Tugas</h2>
      <a href="/app/tugas" class="text-kecil">Lihat semua</a>
    </div>
    <KotakTugas tasks={data.inbox.tasks} serverTime={data.inbox.server_time} limit={5} />
  </section>
  <JalanPintas type={data.organization.type} />
{/if}

<div class="mt-5 grid grid-cols-[minmax(0,1fr)] gap-4 laptop:grid-cols-2">
  <KartuUsaha organization={data.organization} />
  {#if !data.user.isVerified}
    <section aria-labelledby="verifikasi" class="rounded-kontrol bg-salinan-jastip p-4">
      <h2 id="verifikasi" class="text-[17px] leading-6 font-bold">
        Verifikasi email Anda dulu untuk melanjutkan.
      </h2>
      <p class="mt-1 text-kecil font-normal text-tinta-redup">
        Tautan verifikasi sudah kami kirim ke {data.user.email}. Sebelum verifikasi, Anda belum bisa
        mengirim ajuan, menandatangani dokumen, atau memesan jastip.
      </p>
      {#if form && 'isResent' in form}
        <p role="status" class="mt-3 text-kecil font-semibold">Tautan baru sudah dikirim.</p>
      {:else}
        <form method="POST" action="?/resend" class="mt-3 flex flex-col gap-3" use:enhance>
          <Captcha bind:token={captchaToken} />
          {#if form?.message}
            <p role="alert" class="text-kecil font-semibold text-cap-merah">{form.message}</p>
          {/if}
          <Tombol type="submit" variant="garis" disabled={!captchaToken}>Kirim ulang tautan</Tombol>
        </form>
      {/if}
    </section>
  {/if}

  {#if data.user.shouldPromptPasskey}
    <section
      aria-labelledby="ajakan-passkey"
      class="flex gap-3 rounded-kontrol bg-karbon-lembut p-4"
    >
      <IkonTile name="passkey" />
      <div class="min-w-0 flex-1">
        <h2 id="ajakan-passkey" class="text-[17px] leading-6 font-bold">
          Masuk lebih cepat dengan passkey
        </h2>
        <p class="mt-1 text-kecil font-normal text-tinta-redup">
          Pakai sidik jari, wajah, atau PIN HP. Tidak perlu mengetik kata sandi lagi.
        </p>
        <div class="mt-3 flex flex-wrap gap-3">
          <Tombol href="/app/pengaturan/keamanan">Buat passkey</Tombol>
          <form method="POST" action="?/snooze" use:enhance>
            <Tombol type="submit" variant="garis">Ingatkan 30 hari lagi</Tombol>
          </form>
        </div>
      </div>
    </section>
  {/if}
</div>
