<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { NAVIGATION } from '#lib/features/navigasi/roles.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import ikonMentah from '#lib/ui/ikon.json';
  import type { IconName } from '#lib/ui/ikon.ts';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import KartuTugas from '#lib/ui/KartuTugas.svelte';
  import LembarNota from '#lib/ui/LembarNota.svelte';
  import Merek from '#lib/ui/Merek.svelte';
  import NavAplikasi from '#lib/ui/NavAplikasi.svelte';
  import Penghitung from '#lib/ui/Penghitung.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import BagianData from './BagianData.svelte';
  import BagianGrafik from './BagianGrafik.svelte';
  import BagianUmpanBalik from './BagianUmpanBalik.svelte';

  const ICON_NAMES = Object.keys(ikonMentah) as IconName[];
  let remaining = $state(2);
  let amount: number | null = $state(53750);
</script>

<svelte:head>
  <title>Komponen: Tepati</title>
</svelte:head>

<div class="wadah flex flex-col gap-10 py-8 pb-28">
  <header class="flex flex-col gap-2">
    <Merek />
    <h1 class="text-judul font-extrabold">Komponen sistem desain</h1>
  </header>

  <section aria-labelledby="tombol" class="flex flex-col gap-3">
    <h2 id="tombol" class="text-judul-kartu font-bold">Tombol</h2>
    <div class="flex flex-wrap gap-3">
      <Tombol>Kirim ke penitip</Tombol>
      <Tombol variant="garis">Penitip di sini</Tombol>
      <Tombol variant="setuju">Sesuai</Tombol>
      <Tombol variant="tolak">Tolak, beri alasan</Tombol>
      <Tombol isBusy>Menyimpan</Tombol>
    </div>
  </section>

  <section aria-labelledby="nota" class="grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-2">
    <h2 id="nota" class="text-judul-kartu font-bold laptop:col-span-2">Lembar Nota dan Cap</h2>
    <LembarNota number="HS-202612-0014" date="7 Des 2026" label="Lembar hitung sisa Warung Bu Sri">
      {#snippet stamp()}<Cap text="SESUAI" label="Status: sesuai" />{/snippet}
      <div class="flex items-center justify-between gap-3 py-3">
        <span class="font-semibold">Roti Manis</span>
        <Penghitung label="sisa Roti Manis" caption="sisa" bind:value={remaining} max={20} />
      </div>
      <div class="flex justify-between border-t border-tinta pt-2 text-[17px] font-semibold">
        <span>harus setor</span><span>{formatRupiah((20 - remaining) * 1500)}</span>
      </div>
    </LembarNota>
    <LembarNota
      number="JS-202612-0031"
      date="7 Des 2026"
      tone="jastip"
      label="Tagihan jastip Laras"
    >
      {#snippet stamp()}<Cap text="DISANGGAH" label="Status: disanggah" color="magenta" />{/snippet}
      <div class="flex justify-between py-3">
        <span>Keripik Tempe x3</span><span>Rp78.000</span>
      </div>
      <div class="flex flex-wrap gap-3 py-2">
        <Cap text="LUNAS" label="Status: lunas" />
        <Cap text="DITOLAK" label="Status: ditolak" color="merah" />
        <Cap text="MENUNGGU" label="Status: menunggu" color="kuning" />
      </div>
    </LembarNota>
  </section>

  <section aria-labelledby="isian" class="flex max-w-[480px] flex-col gap-3">
    <h2 id="isian" class="text-judul-kartu font-bold">Isian Rupiah</h2>
    <IsianRupiah label="Jumlah dibayar" name="amount" bind:amount />
  </section>

  <section aria-labelledby="tugas" class="flex flex-col gap-3">
    <h2 id="tugas" class="text-judul-kartu font-bold">Kartu Tugas</h2>
    <KartuTugas
      icon="hitung-sisa"
      title="Hitung sisa Roti Mas Anton"
      detail="4 barang, stok 50"
      countdown="dalam 31 jam, lewat dari itu penitip boleh menghitung sendiri"
      actionLabel="Hitung"
      actionHref="#tugas"
    />
    <KartuTugas
      icon="kotak"
      tone="jastip"
      title="Terima kiriman Keripik Bu Lilis"
      detail="Surat Jalan TM-0042, tiba 06.12"
      countdown="foto bukti terima dalam 47 menit"
      isUrgent
      actionLabel="Periksa"
      actionHref="#tugas"
    />
    <KartuTugas
      icon="dompet"
      tone="masalah"
      title="Setor ke Kue Bolu Dewi"
      detail="Rp84.000 dari hitung sisa 5 Des"
      countdown="jatuh tempo besok"
      actionLabel="Bayar"
      actionHref="#tugas"
      isSecondaryAction
    />
  </section>

  <section aria-labelledby="ikon" class="flex flex-col gap-3">
    <h2 id="ikon" class="text-judul-kartu font-bold">Ikon</h2>
    <ul class="grid grid-cols-[repeat(auto-fill,minmax(120px,1fr))] gap-3">
      {#each ICON_NAMES as name (name)}
        <li class="flex items-center gap-2 rounded-kontrol bg-lembar p-3 text-kecil">
          <Ikon {name} />{name}
        </li>
      {/each}
    </ul>
  </section>

  <BagianData />
  <BagianGrafik />
  <BagianUmpanBalik />
</div>

<NavAplikasi label="Contoh navigasi toko" items={NAVIGATION.toko.primary} currentHref="/app" />
