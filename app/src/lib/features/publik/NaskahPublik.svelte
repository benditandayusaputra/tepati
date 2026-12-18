<script lang="ts">
  import { CONTACT_HREF, NASKAH_UPDATED, type Naskah } from './naskah';

  let { naskah }: { naskah: Naskah } = $props();
  const id = $props.id();
</script>

<svelte:head>
  <title>{naskah.title}: Tepati</title>
  <meta name="description" content={naskah.lead} />
</svelte:head>

<article class="rounded-kartu bg-lembar p-[clamp(20px,4vw,40px)]">
  <header class="max-w-[68ch]">
    <h1 class="text-judul-bagian font-extrabold">{naskah.title}</h1>
    <p class="mt-2 text-besar text-tinta-redup">{naskah.lead}</p>
    <p class="mt-2 text-kecil text-tinta-redup">Berlaku sejak {NASKAH_UPDATED}</p>
  </header>
  {#each naskah.sections as section, index (section.title)}
    <section
      aria-labelledby="{id}-{index}"
      class="mt-7 grid grid-cols-[minmax(0,1fr)] gap-x-8 gap-y-2 border-t border-garis-tipis pt-6 laptop:grid-cols-[minmax(0,1fr)_minmax(0,2.4fr)]"
    >
      <h2 id="{id}-{index}" class="text-besar font-bold">{section.title}</h2>
      <div class="flex max-w-[68ch] flex-col gap-3">
        {#each section.points as point (point)}<p>{point}</p>{/each}
      </div>
    </section>
  {/each}
  <p class="mt-7 border-t border-garis-tipis pt-6 text-tinta-redup">
    Ada pertanyaan atau permintaan soal data Anda?
    <a href={CONTACT_HREF} rel="noopener" target="_blank">Tulis di halaman GitHub Tepati</a>.
  </p>
</article>
