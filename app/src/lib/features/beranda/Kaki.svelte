<script lang="ts">
  import { usePwa } from '#lib/features/pwa/pwa.svelte.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Merek from '#lib/ui/Merek.svelte';

  const COLUMNS = [
    {
      title: 'Fitur',
      links: [
        { href: '#alur', label: 'Titip jual' },
        { href: '/cari/jastip', label: 'Jastip' },
        { href: '#alur', label: 'Jadwal toko dan rencana antar' },
        { href: '#alur', label: 'Surat Jalan berfoto' },
        { href: '#percaya', label: 'Pembukuan SAK EMKM' },
      ],
    },
    {
      title: 'Bantuan',
      links: [
        { href: '#alur', label: 'Cara kerja' },
        { href: '/cari/toko', label: 'Cari toko' },
        { href: '/cari/penitip', label: 'Cari penitip' },
        { href: '/cari/jastip', label: 'Cari sesi jastip' },
      ],
    },
    {
      title: 'Kepercayaan',
      links: [
        { href: '/cek', label: 'Cek keaslian dokumen' },
        { href: '#percaya', label: 'Keamanan dan passkey' },
        { href: '/ketentuan', label: 'Ketentuan' },
        { href: '/privasi', label: 'Kebijakan privasi' },
      ],
    },
  ];

  const pwa = usePwa();
  let installHint = $state('');

  function install() {
    if (pwa.installEvent) {
      void pwa.install();
      return;
    }
    installHint = pwa.isIos
      ? 'Ketuk tombol Bagikan di Safari, lalu pilih Tambahkan ke Layar Utama.'
      : 'Buka menu peramban, lalu pilih Pasang aplikasi atau Tambahkan ke layar utama.';
  }
</script>

<footer class="bg-tinta text-karbon-lembut">
  <div class="wadah pt-[clamp(40px,6vw,64px)] pb-8">
    <div
      class="grid grid-cols-2 gap-x-5 gap-y-7 hp:grid-cols-3 hp:gap-8 laptop:grid-cols-[minmax(0,1.5fr)_repeat(3,minmax(0,1fr))]"
    >
      <div class="col-span-full flex flex-col items-start gap-3 laptop:col-span-1">
        <Merek isInverse />
        <p class="font-bold text-putih">Titip apa pun, janjinya ditepati.</p>
        <p class="max-w-[40ch] text-[15px] leading-[23px]">
          Catatan titip jual dan jastip yang disetujui dua pihak, untuk UMKM Indonesia.
        </p>
        {#if !pwa.isStandalone}
          <button
            type="button"
            class="mt-1 inline-flex min-h-11 items-center gap-2 rounded-kontrol border-[1.5px] border-il-biru-muda px-4 font-bold text-putih"
            onclick={install}
          >
            <Ikon name="pasang-hp" size={20} />Pasang di HP
          </button>
          {#if installHint}<p role="status" class="text-kecil">{installHint}</p>{/if}
        {/if}
      </div>
      {#each COLUMNS as column (column.title)}
        <nav aria-label={column.title}>
          <h3 class="text-[15px] leading-[22px] font-extrabold text-putih">{column.title}</h3>
          <ul class="mt-3 grid gap-2.5 text-[15px]">
            {#each column.links as link (link.label)}
              <li>
                <a
                  href={link.href}
                  class="inline-block py-0.5 text-il-biru-muda no-underline hover:text-putih hover:underline"
                  >{link.label}</a
                >
              </li>
            {/each}
          </ul>
        </nav>
      {/each}
    </div>
    <div
      class="mt-10 flex flex-wrap justify-between gap-3 border-t border-tinta-redup pt-5 text-kecil text-il-biru-muda"
    >
      <span>© 2026 Tepati. Karya untuk Techcomfest 2027, kategori Web Application.</span>
      <a href="/cek" class="inline-flex items-center gap-2 text-il-biru-muda no-underline">
        <Ikon name="segel" size={16} />Dokumen bersegel bisa dicek di halaman Cek
      </a>
    </div>
  </div>
</footer>
