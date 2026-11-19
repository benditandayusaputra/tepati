<script lang="ts">
  import { TURNSTILE_SITE_KEY } from '$app/env/public';
  import { loadTurnstile } from './turnstile';

  interface Props {
    token: string;
  }

  let { token = $bindable() }: Props = $props();
  let container: HTMLDivElement | undefined = $state();
  let hasFailed = $state(false);

  $effect(() => {
    if (!container) return;
    let widgetId: string | undefined;
    const target = container;
    loadTurnstile()
      .then((turnstile) => {
        widgetId = turnstile.render(target, {
          sitekey: TURNSTILE_SITE_KEY,
          language: 'id',
          appearance: 'interaction-only',
          size: 'flexible',
          callback: (value) => (token = value),
          'expired-callback': () => (token = ''),
          'error-callback': () => (token = ''),
        });
      })
      .catch(() => (hasFailed = true));
    return () => {
      if (widgetId) window.turnstile?.remove(widgetId);
    };
  });
</script>

<div bind:this={container} class="w-full empty:hidden"></div>
<input type="hidden" name="captcha_token" value={token} />
{#if hasFailed}
  <p role="alert" class="text-kecil font-semibold text-cap-merah">
    Verifikasi keamanan gagal dimuat. Periksa koneksi, lalu muat ulang halaman.
  </p>
{/if}
