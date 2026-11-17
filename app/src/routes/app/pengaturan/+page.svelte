<script lang="ts">
  import PengaturanDorong from '#lib/features/dorong/PengaturanDorong.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Akun: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Akun</h1>
<p class="mt-1 text-tinta-redup">{data.user.fullName}, {data.user.email}</p>

<ul class="mt-5 flex flex-col gap-2.5">
  <li>
    <a
      href="/app/pengaturan/keamanan"
      class="flex min-h-14 items-center gap-3 rounded-kontrol bg-lembar px-4 py-3 font-semibold text-tinta no-underline"
    >
      <span class="text-karbon"><Ikon name="passkey" /></span>Keamanan: passkey, kata sandi, dan
      sesi
    </a>
  </li>
</ul>

<div class="mt-6 max-w-xl"><PengaturanDorong /></div>

<form method="POST" action="?/logout" class="mt-6">
  <Tombol type="submit" variant="garis">Keluar</Tombol>
</form>
