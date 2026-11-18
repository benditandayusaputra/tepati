<script lang="ts">
  import { KIND_STYLES } from '#lib/features/cari/jenis.ts';
  import type { ListingKind } from '#lib/features/cari/types.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

  interface SearchKind {
    key: ListingKind;
    title: string;
    body: string;
    placeholder: string;
  }

  const KINDS: SearchKind[] = [
    {
      key: 'toko',
      title: 'Cari toko',
      body: 'Warung, kantin, dan toko yang menerima titipan di dekat dapur Anda.',
      placeholder: 'Contoh: warung, kantin sekolah',
    },
    {
      key: 'penitip',
      title: 'Cari penitip',
      body: 'Pembuat roti, kue, dan keripik yang mencari toko untuk dititipi.',
      placeholder: 'Contoh: bakpia, keripik tempe',
    },
    {
      key: 'jastip',
      title: 'Cari jastip',
      body: 'Sesi jastip yang sedang menerima pesanan, lengkap dengan batas dana titipan.',
      placeholder: 'Contoh: oleh-oleh Bandung',
    },
  ];

  let selected: ListingKind = $state('toko');
  let current = $derived(KINDS.find((kind) => kind.key === selected));
</script>

<section id="cari" aria-labelledby="judul-cari" class="wadah jarak-bagian">
  <h2 id="judul-cari" class="text-judul-bagian font-extrabold">Cari mitra di sekitar Anda</h2>
  <p class="mt-2 max-w-[62ch] text-[17px] leading-[26px] text-tinta-redup">
    Lihat toko, penitip, dan jastiper tanpa perlu masuk. Tampilkan sebagai galeri atau peta, lalu
    masuk saat siap bekerja sama.
  </p>
  <ul class="mt-7 grid grid-cols-[minmax(0,1fr)] gap-4 tablet:grid-cols-3">
    {#each KINDS as kind (kind.key)}
      {@const style = KIND_STYLES[kind.key]}
      <li class="flex">
        <a
          href="/cari/{kind.key}"
          class="group flex w-full flex-col overflow-hidden rounded-kartu border-2 border-garis-tipis bg-lembar text-tinta no-underline shadow-sm shadow-tinta/10 transition hover:-translate-y-0.5 hover:border-karbon hover:text-tinta hover:shadow-lg hover:shadow-tinta/15 motion-reduce:transition-none motion-reduce:hover:translate-y-0"
        >
          <span class="relative block h-36 overflow-hidden pt-4 {style.cover}">
            <span class="mx-auto block w-48"
              ><Ilustrasi id={style.illustration} isDecorative /></span
            >
            <span
              class="absolute top-3 left-3 grid size-10 place-items-center rounded-ikon bg-lembar shadow-md shadow-tinta/15 {style.ink}"
            >
              <Ikon name={style.icon} size={22} />
            </span>
          </span>
          <span class="flex flex-col gap-1 p-4">
            <span class="text-besar font-bold group-hover:underline">{kind.title}</span>
            <span class="text-kecil text-tinta-redup">{kind.body}</span>
          </span>
        </a>
      </li>
    {/each}
  </ul>
  <form
    method="GET"
    action="/cari/{selected}"
    role="search"
    aria-label="Cari mitra dengan kata kunci"
    class="mt-5 grid grid-cols-[minmax(0,1fr)] gap-3 rounded-panel bg-lembar p-4 shadow-lg shadow-tinta/10 tablet:grid-cols-[minmax(0,180px)_minmax(0,1fr)_auto_auto] tablet:items-end laptop:p-6"
  >
    <div class="flex flex-col gap-1.5">
      <label for="cari-di" class="text-kecil font-semibold">Cari di</label>
      <select
        id="cari-di"
        bind:value={selected}
        class="min-h-11 rounded-kontrol border-[1.5px] border-garis-isian bg-lembar px-3 py-2.5 text-isi"
      >
        {#each KINDS as kind (kind.key)}
          <option value={kind.key}>{KIND_STYLES[kind.key].label}</option>
        {/each}
      </select>
    </div>
    <div class="flex flex-col gap-1.5">
      <label for="cari-kata" class="text-kecil font-semibold">Kata kunci</label>
      <input
        id="cari-kata"
        name="q"
        type="search"
        placeholder={current?.placeholder}
        class="min-h-11 rounded-kontrol border-[1.5px] border-garis-isian bg-lembar px-3 py-2.5 text-isi"
      />
    </div>
    <Tombol type="submit"><Ikon name="cari" size={18} />{current?.title ?? 'Cari'}</Tombol>
    <Tombol variant="garis" href="/cari/{selected}?tampilan=peta">
      <Ikon name="lokasi" size={18} />Lihat di peta
    </Tombol>
  </form>
</section>
