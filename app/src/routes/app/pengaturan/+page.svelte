<script lang="ts">
  import AlamatKirim from '#lib/features/akun/AlamatKirim.svelte';
  import EmailAkun from '#lib/features/akun/EmailAkun.svelte';
  import FormProfil from '#lib/features/akun/FormProfil.svelte';
  import { LOGOUT_PROMPT } from '#lib/features/akun/logout.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  const confirmation = useConfirmation();

  const LINKS: { href: string; icon: IconName; label: string; caption: string }[] = [
    {
      href: '/app/pengaturan/keamanan',
      icon: 'passkey',
      label: 'Keamanan',
      caption: 'Kata sandi, passkey, dan keluar dari semua perangkat',
    },
    {
      href: '/app/pengaturan/pemberitahuan',
      icon: 'lonceng',
      label: 'Pemberitahuan dorong',
      caption: 'Aktifkan atau matikan di perangkat ini',
    },
  ];
</script>

<svelte:head>
  <title>Pengaturan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Pengaturan</h1>
<p class="mt-1 text-tinta-redup">
  Profil, email, alamat kirim, keamanan, dan pemberitahuan akun Anda.
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <FormProfil
    fullName={data.user.fullName}
    whatsApp={data.user.whatsApp}
    avatarFileID={data.user.avatarFileID}
    failure={form?.section === 'profile' ? form : null}
  />
  <div class="flex min-w-0 flex-col gap-5">
    <EmailAkun
      email={data.user.email}
      isVerified={data.user.isVerified}
      isDemo={data.user.isDemo}
    />
    <nav aria-label="Pengaturan lain">
      <ul class="flex flex-col gap-2.5">
        {#each LINKS as link (link.href)}
          <li>
            <a
              href={link.href}
              class="flex min-h-14 items-center gap-3 rounded-kontrol bg-lembar px-4 py-3 font-semibold text-tinta no-underline hover:bg-kanvas"
            >
              <span class="text-karbon"><Ikon name={link.icon} /></span>
              <span>
                {link.label}
                <span class="block text-[13px] leading-[18px] font-normal text-tinta-redup">
                  {link.caption}
                </span>
              </span>
            </a>
          </li>
        {/each}
      </ul>
    </nav>
    <form method="POST" action="?/logout" onsubmit={confirmation.submitAfterConfirm(LOGOUT_PROMPT)}>
      <Tombol type="submit" variant="garis">Keluar</Tombol>
    </form>
  </div>
  <AlamatKirim addresses={data.addresses} provinces={data.provinces} />
</div>
