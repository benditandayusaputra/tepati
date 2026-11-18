<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import Ikon from '#lib/ui/Ikon.svelte';
  import {
    MAP_VIEW,
    VIEW_PARAM,
    businessOriginHref,
    hrefWith,
    originLabel,
    originOf,
    pointHref,
  } from './search';

  interface Props {
    canUseBusiness: boolean;
  }

  let { canUseBusiness }: Props = $props();
  let problem = $state('');
  let isLocating = $state(false);
  let hasPoint = $derived(originOf(page.url) !== null);

  function useDevice() {
    if (!('geolocation' in navigator)) {
      problem = 'Peramban ini tidak bisa membaca lokasi. Pilih titik di peta.';
      return;
    }
    isLocating = true;
    navigator.geolocation.getCurrentPosition(
      (position) => {
        isLocating = false;
        const { latitude, longitude } = position.coords;
        void goto(pointHref(page.url, { latitude, longitude }), { reset: false });
      },
      () => {
        isLocating = false;
        problem = 'Lokasi perangkat tidak bisa dibaca. Pilih titik di peta.';
      },
    );
  }

  const OPTION =
    'inline-flex min-h-11 items-center gap-2 rounded-kontrol border-[1.5px] px-4 text-[15px] font-bold no-underline';
</script>

<section aria-labelledby="judul-asal" class="flex flex-col gap-2">
  <h2 id="judul-asal" class="text-kecil font-semibold">Hitung jarak dari</h2>
  <div class="flex flex-wrap gap-2">
    {#if canUseBusiness}
      <a
        href={businessOriginHref(page.url)}
        aria-current={hasPoint ? undefined : 'true'}
        class="{OPTION} {hasPoint
          ? 'border-garis-isian text-tinta'
          : 'border-karbon bg-karbon-lembut text-karbon'}"
      >
        <Ikon name="toko" size={18} />Lokasi usaha
      </a>
    {/if}
    <button
      type="button"
      class="{OPTION} border-garis-isian bg-lembar text-tinta"
      aria-busy={isLocating}
      onclick={useDevice}
    >
      <Ikon name="lokasi" size={18} />{isLocating ? 'Membaca lokasi' : 'Lokasi saya sekarang'}
    </button>
    <a
      href={hrefWith(page.url, { [VIEW_PARAM]: MAP_VIEW })}
      class="{OPTION} border-garis-isian text-tinta"
    >
      <Ikon name="cari" size={18} />Pilih titik di peta
    </a>
  </div>
  <p role="status" class="text-kecil text-tinta-redup">
    {problem || originLabel(page.url, canUseBusiness)}
  </p>
</section>
