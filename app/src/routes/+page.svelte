<script lang="ts">
  import '#lib/ui/ilustrasi/animasi.css';
  import AjakanCoba from '#lib/features/beranda/AjakanCoba.svelte';
  import CariMitra from '#lib/features/beranda/CariMitra.svelte';
  import Alur from '#lib/features/beranda/Alur.svelte';
  import CobaNota from '#lib/features/beranda/CobaNota.svelte';
  import DaftarBerikon from '#lib/features/beranda/DaftarBerikon.svelte';
  import Kaki from '#lib/features/beranda/Kaki.svelte';
  import Kepala from '#lib/features/beranda/Kepala.svelte';
  import Pembuka from '#lib/features/beranda/Pembuka.svelte';
  import { PROBLEMS, SAFEGUARDS } from '#lib/features/beranda/points.ts';
  import UntukSiapa from '#lib/features/beranda/UntukSiapa.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Tepati: titip jual dan jastip yang disetujui dua pihak</title>
  <meta
    name="description"
    content="Tepati mencatat titip jual dan jastip UMKM dari kesepakatan sampai setoran. Setiap angka disetujui dua pihak, lalu disegel."
  />
  <meta property="og:title" content="Tepati: titip apa pun, janjinya ditepati" />
  <meta
    property="og:description"
    content="Catatan titip jual dan jastip yang disetujui dua pihak, untuk UMKM Indonesia."
  />
  <meta property="og:image" content="/ikon/ikon-512.png" />
</svelte:head>

<Kepala isSignedIn={data.isSignedIn} />
<main data-gulir-halus>
  <Pembuka />
  <CobaNota />
  <DaftarBerikon
    id="judul-masalah"
    variant="masalah"
    title="Titip jual sering retak di hal kecil yang cuma diingat."
    points={PROBLEMS}
  />
  <CariMitra />
  <Alur />
  <DaftarBerikon
    id="judul-percaya"
    variant="percaya"
    title="Dibuat supaya bisa dipercaya dua pihak"
    points={SAFEGUARDS}
  />
  <UntukSiapa />
  <AjakanCoba />
</main>
<Kaki />
