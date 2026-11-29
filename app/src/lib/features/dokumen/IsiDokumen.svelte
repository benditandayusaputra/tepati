<script lang="ts">
  import LembarNota from '#lib/ui/LembarNota.svelte';
  import Cap from '#lib/ui/Cap.svelte';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { amountRowsOf, isTotalRow } from './baris';
  import { METHOD_LABELS, PART_LABELS, type DocumentDetail, type Party } from './types';

  interface Props {
    document: DocumentDetail;
  }

  let { document }: Props = $props();
  let parties = $derived(
    [document.offer.offerer, document.offer.acceptor].filter(
      (party): party is Party => party !== null,
    ),
  );
</script>

<LembarNota
  number={document.number}
  date={formatDateTimeInZone(document.created_at, document.offer.display_zone)}
  label="Lembar {document.offer.title}"
>
  {#snippet stamp()}
    {#if document.status === 'EFFECTIVE'}
      <Cap text="BERLAKU" label="Dokumen berlaku" color="hijau" />
    {:else}
      <Cap text="MENUNGGU" label="Menunggu tanda tangan" color="kuning" />
    {/if}
  {/snippet}
  <h2 class="mt-3 font-sans text-judul-kartu font-bold">{document.offer.title}</h2>

  <h3 class="mt-4 font-sans font-bold">Ringkasan mudah</h3>
  <ul class="mt-1 list-disc pl-5 font-sans text-isi">
    {#each document.offer.summary as point (point)}
      <li>{point}</li>
    {/each}
  </ul>

  <h3 class="mt-4 font-sans font-bold">Para pihak</h3>
  {#each parties as party (party.org_name)}
    <p class="font-sans text-isi">
      {party.role}: {party.org_name}, {party.address}, diwakili {party.owner_name}
    </p>
  {/each}

  {#each document.offer.sections as section (section.heading)}
    {@const rows = amountRowsOf(section.paragraphs)}
    <h3 class="mt-4 font-sans font-bold">{section.heading}</h3>
    {#if rows}
      <table class="mt-1 w-full font-sans text-isi">
        <caption class="sr-only">{section.heading}</caption>
        <thead class="sr-only">
          <tr><th scope="col">Akun</th><th scope="col">Jumlah</th></tr>
        </thead>
        <tbody>
          {#each rows as row, index (index)}
            <tr class="border-t border-garis-tipis {isTotalRow(row) ? 'font-bold' : ''}">
              <td class="py-1 pr-3">{row.label}</td>
              <td class="py-1 text-right whitespace-nowrap angka">{row.amount}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {:else}
      {#each section.paragraphs as paragraph (paragraph)}
        <p class="font-sans text-isi">{paragraph}</p>
      {/each}
    {/if}
  {/each}

  <h3 class="mt-4 font-sans font-bold">Tanda tangan elektronik</h3>
  {#each document.signatures as signature (signature.part)}
    <p class="text-[13px]">
      {PART_LABELS[signature.part]}: {signature.signer_name}, {signature.signer_title}
      {signature.org_name}, {signature.signed_label}, {METHOD_LABELS[signature.method]}
    </p>
  {/each}
</LembarNota>
