<script lang="ts">
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ORGANIZATION_TYPE_LABELS, type OrganizationSummary } from './types';

  interface Props {
    organization: OrganizationSummary | null;
  }

  let { organization }: Props = $props();
</script>

<section
  aria-labelledby="usaha-anda"
  class="flex gap-3 rounded-kontrol bg-lembar p-4 shadow-lembar"
>
  <IkonTile name="toko" />
  <div class="min-w-0 flex-1">
    {#if organization}
      <h2 id="usaha-anda" class="text-[17px] leading-6 font-bold">{organization.name}</h2>
      <p class="mt-1 text-kecil text-tinta-redup">{ORGANIZATION_TYPE_LABELS[organization.type]}</p>
      <div class="mt-3 flex flex-wrap gap-3">
        <Tombol variant="garis" href="/app/usaha">Profil usaha</Tombol>
        {#if organization.type === 'STORE'}
          <Tombol variant="garis" href="/app/jadwal">Jadwal toko</Tombol>
        {/if}
        <Tombol variant="garis" href="/app/dokumen">Dokumen</Tombol>
      </div>
    {:else}
      <h2 id="usaha-anda" class="text-[17px] leading-6 font-bold">Punya usaha?</h2>
      <p class="mt-1 text-kecil text-tinta-redup">
        Daftarkan toko, usaha titip jual, atau jasa titip Anda untuk mulai bermitra.
      </p>
      <div class="mt-3 flex flex-wrap gap-3">
        <Tombol href="/app/usaha/baru">Daftarkan usaha</Tombol>
        <Tombol variant="garis" href="/app/dokumen">Dokumen</Tombol>
      </div>
    {/if}
  </div>
</section>
