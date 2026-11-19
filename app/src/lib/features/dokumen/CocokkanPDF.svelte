<script lang="ts">
  import { sha256Hex } from '#lib/domain/canonical.ts';

  interface Props {
    expectedHash: string;
  }

  let { expectedHash }: Props = $props();
  let verdict: 'cocok' | 'beda' | null = $state(null);
  let fileName = $state('');
  let isDragging = $state(false);
  const id = $props.id();

  async function check(file: File | undefined) {
    if (!file) return;
    fileName = file.name;
    const hash = await sha256Hex(await file.arrayBuffer());
    verdict = hash === expectedHash ? 'cocok' : 'beda';
  }

  function drop(event: DragEvent) {
    event.preventDefault();
    isDragging = false;
    void check(event.dataTransfer?.files[0]);
  }
</script>

<section aria-labelledby="{id}-judul" class="rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 id="{id}-judul" class="text-judul-kartu font-bold">Cocokkan berkas PDF</h2>
  <p class="mt-1 text-kecil text-tinta-redup">
    Pemeriksaan dilakukan di perangkat ini. Berkas tidak diunggah.
  </p>
  <label
    for={id}
    ondragover={(event) => {
      event.preventDefault();
      isDragging = true;
    }}
    ondragleave={() => (isDragging = false)}
    ondrop={drop}
    class="mt-3 flex min-h-24 cursor-pointer items-center justify-center rounded-kontrol border-2 border-dashed p-4 text-center font-semibold {isDragging
      ? 'border-karbon bg-karbon-lembut'
      : 'border-garis-isian'}"
  >
    Jatuhkan PDF di sini atau pilih berkas
  </label>
  <input
    {id}
    type="file"
    accept="application/pdf"
    class="sr-only"
    onchange={(event) => check(event.currentTarget.files?.[0])}
  />
  {#if verdict === 'cocok'}
    <p role="status" class="mt-3 font-semibold text-cap-hijau">
      {fileName} cocok dengan PDF resmi. Berkas ini belum diubah sejak diterbitkan.
    </p>
  {:else if verdict === 'beda'}
    <p role="status" class="mt-3 font-semibold text-cap-merah">
      {fileName} tidak cocok dengan PDF resmi. Berkas yang dicetak ulang dari peramban atau diubah selalu
      berbeda. Unduh PDF resmi dari aplikasi Tepati lalu cocokkan lagi.
    </p>
  {/if}
</section>
