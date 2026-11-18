<script lang="ts">
  import { limitMessage } from './pajak';
  import type { TaxYear } from './types-laporan';

  interface Props {
    year: TaxYear;
  }

  let { year }: Props = $props();
  let limit = $derived(limitMessage(year));
  let limitEdge = $derived(year.limit === 'OVER_LIMIT' ? 'border-cap-merah' : 'border-cap-kuning');

  const NOTE = 'rounded-kontrol border-l-4 bg-lembar p-4 text-kecil';
</script>

{#if year.notice === 'COOPERATIVE_LIMIT'}
  <p class="{NOTE} border-karbon">
    Koperasi hanya boleh memakai PPh final UMKM paling lama 4 tahun sejak terdaftar. Pastikan masa
    itu belum lewat.
  </p>
{/if}
{#if limit}
  <p role="status" class="{NOTE} font-semibold {limitEdge}">{limit}</p>
{/if}
{#if year.taxpayer_form === 'INDIVIDUAL'}
  <p class="{NOTE} border-karbon">
    Peredaran bruto sebelum tanggal mulai pembukuan tidak ikut dihitung.
  </p>
{/if}
