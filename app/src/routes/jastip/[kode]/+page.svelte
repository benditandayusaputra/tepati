<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import BagikanTautan from '#lib/features/jastip/BagikanTautan.svelte';
  import FormPesanan from '#lib/features/jastip/FormPesanan.svelte';
  import { HANDOVERS, feeLabel, trustLabel } from '#lib/features/jastip/labels.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let session = $derived(data.view.session);
</script>

<svelte:head>
  <title>{session.title}: Tepati</title>
</svelte:head>

<main class="mx-auto flex max-w-5xl flex-col gap-6 p-4">
  <header>
    <h1 class="text-judul font-extrabold">{session.title}</h1>
    <p class="mt-1 text-tinta-redup">Oleh {session.jastiper_name}</p>
    {#if session.jastiper_slug}
      <a href="/j/{session.jastiper_slug}" class="inline-flex min-h-11 items-center font-semibold"
        >Profil {session.jastiper_name}</a
      >
    {/if}
    <p class="mt-1 text-kecil angka">{trustLabel(data.view.trust_limit, data.view.trust_held)}</p>
    {#if data.view.is_frozen}
      <p role="alert" class="mt-2 font-semibold text-cap-merah">
        Sesi ini dibekukan sementara. Ada pengembalian dana lewat tempo.
      </p>
    {/if}
  </header>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-2">
    <section aria-labelledby="syarat" class="flex flex-col gap-2 rounded-kartu bg-lembar p-5">
      <h2 id="syarat" class="text-judul-kartu font-bold">Syarat sesi</h2>
      <p class="text-kecil">
        Batas pesan {formatDateTimeInZone(session.order_deadline, session.timezone)}
      </p>
      <p class="text-kecil">
        Upah jasa {feeLabel(session)}, {HANDOVERS[session.handover] ?? session.handover}
      </p>
      <p class="text-kecil angka">Sisa kuota {data.view.orders_left} pesanan</p>
      <ul class="mt-2 flex flex-col gap-1 text-kecil">
        {#each data.view.items as item (item.id)}
          <li class="flex justify-between gap-3">
            <span>{item.name}</span><span class="angka">{formatRupiah(item.estimate)}</span>
          </li>
        {/each}
      </ul>
    </section>
    {#if !data.view.is_open}
      <p class="rounded-kontrol bg-lembar p-4">Sesi ini tidak sedang menerima pesanan.</p>
    {:else if data.isSignedIn}
      <FormPesanan view={data.view} addresses={data.addresses} />
    {:else}
      <Tombol href="/masuk?ke=/jastip/{session.code}">Masuk untuk memesan</Tombol>
    {/if}
  </div>
  <BagikanTautan
    path="/jastip/{session.code}"
    text="Pesan lewat jastip {session.title}:"
    heading="Bagikan sesi"
  />
</main>
