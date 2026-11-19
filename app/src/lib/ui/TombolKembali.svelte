<script lang="ts">
  import { afterNavigate } from '$app/navigation';
  import { isSameOriginReferrer } from '#lib/features/cari/search.ts';
  import Ikon from './Ikon.svelte';

  interface Props {
    fallbackHref: string;
  }

  let { fallbackHref }: Props = $props();
  let hasPrevious = $state(false);

  afterNavigate(({ from }) => {
    hasPrevious ||= Boolean(from) || isSameOriginReferrer(document.referrer, location.origin);
  });

  function goBack(event: MouseEvent) {
    if (!hasPrevious) return;
    event.preventDefault();
    history.back();
  }
</script>

<a
  href={fallbackHref}
  aria-label="Kembali ke halaman sebelumnya"
  onclick={goBack}
  class="-ml-3 inline-grid min-h-11 min-w-11 place-items-center rounded-kontrol text-tinta no-underline hover:bg-karbon-lembut"
>
  <Ikon name="kembali" size={24} />
</a>
