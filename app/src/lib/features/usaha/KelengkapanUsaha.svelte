<script lang="ts">
  import { enhance } from '$app/forms';
  import { submitWithFeedback } from '#lib/features/akun/submit.ts';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { MyOrganization } from './types';

  interface Props {
    mine: MyOrganization;
    listingError?: string;
  }

  let { mine, listingError }: Props = $props();
  const toasts = useToasts();
  let isSaving = $state(false);
  let organization = $derived(mine.organization);
  let percent = $derived(
    Math.round((mine.completeness.done / Math.max(1, mine.completeness.total)) * 100),
  );
</script>

<section
  aria-labelledby="kelengkapan"
  class="rounded-kartu bg-lembar p-5 shadow-md shadow-tinta/10"
>
  <div class="flex items-center gap-3">
    <IkonTile name="bintang" tone="untung" />
    <h2 id="kelengkapan" class="text-judul-kartu font-bold">Kelengkapan profil</h2>
  </div>
  <div class="mt-3 flex items-center gap-3">
    <progress
      class="h-2 w-full accent-cap-hijau"
      max={mine.completeness.total}
      value={mine.completeness.done}
      aria-label="Kelengkapan profil {percent} persen"
    ></progress>
    <span class="font-mono text-kecil font-semibold">{percent}%</span>
  </div>
  {#if mine.completeness.missing.length > 0}
    <p class="mt-2 text-kecil text-tinta-redup">
      Belum diisi: {mine.completeness.missing.join(', ')}.
    </p>
  {/if}

  <form
    method="POST"
    action="?/listing"
    use:enhance={submitWithFeedback({
      toasts,
      success: 'Tampilan di direktori diperbarui.',
      reset: false,
      onBusy: (value) => (isSaving = value),
    })}
    class="mt-4 flex flex-col gap-2 border-t border-garis-tipis pt-4"
  >
    <input type="hidden" name="is_listed" value={String(!organization.is_listed)} />
    <p class="text-kecil">
      {organization.is_listed ? 'Usaha tampil di direktori.' : 'Usaha belum tampil di direktori.'}
    </p>
    {#if !organization.is_listed && mine.listing_blockers.length > 0}
      <p class="text-kecil text-tinta-redup">
        Supaya bisa tampil, lengkapi: {mine.listing_blockers.join(', ')}.
      </p>
    {/if}
    {#if listingError}
      <p role="alert" class="text-kecil font-semibold text-cap-merah">{listingError}</p>
    {/if}
    <Tombol type="submit" variant={organization.is_listed ? 'garis' : 'utama'} isBusy={isSaving}>
      {organization.is_listed ? 'Sembunyikan dari direktori' : 'Tampilkan di direktori'}
    </Tombol>
  </form>
</section>
