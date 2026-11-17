<script lang="ts">
  import Tombol from '#lib/ui/Tombol.svelte';
  import KodeQr from './KodeQr.svelte';
  import { ScanState, type KnownPartner } from './scan.svelte';

  interface Props {
    partners: KnownPartner[];
  }

  let { partners }: Props = $props();
  const scan = new ScanState();
  const inputID = $props.id();

  $effect(() => {
    void scan.loadKey();
  });

  function choose(event: Event & { currentTarget: HTMLInputElement }) {
    const [file] = event.currentTarget.files ?? [];
    if (file) void scan.read(file, partners);
    event.currentTarget.value = '';
  }
</script>

<section class="flex flex-col gap-4 rounded-kartu bg-lembar p-5 shadow-lembar">
  <label
    for={inputID}
    class="inline-flex min-h-11 cursor-pointer items-center justify-center rounded-kontrol bg-karbon px-5 py-3 font-bold text-putih"
    >Pindai dari foto</label
  >
  <input
    id={inputID}
    type="file"
    accept="image/*"
    capture="environment"
    class="sr-only"
    onchange={choose}
  />
  {#if scan.key}
    <p class="text-kecil text-tinta-redup">Kunci konfirmasi siap di perangkat ini.</p>
  {/if}
  {#if scan.message}<p role="alert" class="font-semibold text-cap-merah">{scan.message}</p>{/if}
  {#if scan.challenge && !scan.code}
    <div aria-labelledby="ringkasan-tantangan" role="region">
      <h2 id="ringkasan-tantangan" class="text-judul-kartu font-bold">
        Titipan Masuk dicatat {scan.challenge.recorder}
      </h2>
      <p class="text-kecil text-tinta-redup">Kemitraan dengan {scan.partnerName}</p>
      <ul class="mt-2 flex flex-col gap-1">
        {#each scan.challenge.payload.lines as line, index (line.product_id)}
          <li class="flex justify-between">
            <span>{scan.challenge.names[index] ?? line.product_id}</span>
            <span class="font-semibold">{line.qty}</span>
          </li>
        {/each}
      </ul>
    </div>
    <div class="grid grid-cols-2 gap-3">
      <Tombol variant="tolak" onclick={() => scan.decline()}>Tidak sesuai</Tombol>
      <Tombol variant="setuju" onclick={() => void scan.approve()}>Sesuai</Tombol>
    </div>
  {/if}
  {#if scan.code}
    <div class="flex flex-col items-center gap-3">
      <p class="text-kecil">Tunjukkan kode ini ke pencatat.</p>
      <p class="font-mono text-[32px] font-bold tracking-widest" aria-label="Kode balasan">
        {scan.code}
      </p>
      <KodeQr text={scan.code} label="QR kode balasan" />
    </div>
  {/if}
</section>
