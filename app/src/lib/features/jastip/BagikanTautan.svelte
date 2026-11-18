<script lang="ts">
  import { page } from '$app/state';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import { whatsAppHref } from './bagikan';

  interface Props {
    path: string;
    text: string;
    heading: string;
  }

  let { path, text, heading }: Props = $props();

  const LABELS = {
    address: 'Alamat publik',
    copy: 'Salin tautan',
    whatsApp: 'Kirim lewat WhatsApp',
    copied: 'Tautan disalin.',
    notCopied: 'Tautan belum tersalin. Salin dari alamat di atas.',
  };

  const toasts = useToasts();
  let url = $derived(`${page.url.origin}${path}`);

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      toasts.show({ tone: 'berhasil', message: LABELS.copied });
    } catch {
      toasts.show({ tone: 'gagal', message: LABELS.notCopied });
    }
  }
</script>

<section
  id="bagikan"
  aria-labelledby="bagikan-judul"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5"
>
  <h2 id="bagikan-judul" class="text-judul-kartu font-bold">{heading}</h2>
  <p class="flex flex-col gap-1 text-kecil">
    <span class="text-tinta-redup">{LABELS.address}</span>
    <a href={path} class="inline-flex min-h-11 items-center font-semibold break-all angka">{path}</a
    >
  </p>
  <div class="flex flex-wrap gap-3">
    <Tombol variant="garis" onclick={copy}>{LABELS.copy}</Tombol>
    <Tombol variant="garis" href={whatsAppHref(text, url)}>{LABELS.whatsApp}</Tombol>
  </div>
</section>
