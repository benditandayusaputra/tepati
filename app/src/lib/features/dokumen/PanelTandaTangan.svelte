<script lang="ts">
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { SigningState } from './signing.svelte';
  import type { DocumentDetail } from './types';

  interface Props {
    document: DocumentDetail;
  }

  let { document }: Props = $props();
  const signing = new SigningState();

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void signing.sign(document.id);
  }
</script>

<section aria-labelledby="tanda-tangan" class="rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 id="tanda-tangan" class="text-judul-kartu font-bold">Tanda tangan</h2>
  {#if signing.message}
    <p role="status" class="mt-3 font-semibold text-cap-hijau">{signing.message}</p>
  {/if}
  {#if document.can_accept}
    <form class="mt-3 flex flex-col gap-3" onsubmit={submit}>
      <label class="flex min-h-11 items-start gap-3 text-kecil">
        <input
          type="checkbox"
          bind:checked={signing.isStatementAccepted}
          class="mt-0.5 size-5 flex-none accent-karbon"
        />
        <span>{document.accept_statement}</span>
      </label>
      {#if signing.error}
        <p role="alert" class="text-kecil font-semibold text-cap-merah">{signing.error}</p>
      {/if}
      <Tombol type="submit" variant="setuju" isBusy={signing.isBusy}>Tandatangani</Tombol>
      <p class="text-[13px] text-tinta-redup">
        Anda akan diminta konfirmasi identitas dengan passkey atau kata sandi. Tanda tangan ini
        tanpa sertifikat elektronik.
      </p>
    </form>
  {:else if document.status === 'OFFERED'}
    <p class="mt-3 text-kecil text-tinta-redup">Menunggu tanda tangan pihak lain.</p>
  {/if}
  {#if document.has_pdf}
    <Tombol
      class="mt-4 w-full"
      variant="garis"
      href="/api/documents/{document.id}/pdf"
      download="{document.number}.pdf"
    >
      Unduh PDF resmi
    </Tombol>
  {/if}
</section>

<KonfirmasiIdentitas
  bind:isOpen={signing.needsStepUp}
  onConfirmed={() => signing.sign(document.id)}
/>
