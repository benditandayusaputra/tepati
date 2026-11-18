<script lang="ts">
  import '../app.css';
  import type { Snippet } from 'svelte';
  import PitaPwa from '#lib/features/pwa/PitaPwa.svelte';
  import { providePwa } from '#lib/features/pwa/pwa.svelte.ts';
  import BilahMuat from '#lib/ui/BilahMuat.svelte';
  import Konfirmasi from '#lib/ui/Konfirmasi.svelte';
  import { provideConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Toast from '#lib/ui/Toast.svelte';
  import { provideToasts } from '#lib/ui/toast.svelte.ts';

  let { children }: { children: Snippet } = $props();
  const pwa = providePwa();
  provideToasts();
  provideConfirmation();

  $effect(() => {
    document.documentElement.dataset.hydrated = 'true';
    return pwa.connect();
  });
</script>

<BilahMuat />
<PitaPwa />
{@render children()}
<Toast />
<Konfirmasi />
