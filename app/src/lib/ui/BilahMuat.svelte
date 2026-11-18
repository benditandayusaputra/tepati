<script lang="ts">
  import { navigating } from '$app/state';

  const LABEL = 'Memuat halaman';
</script>

{#if navigating.to}
  <div
    role="progressbar"
    aria-label={LABEL}
    class="pointer-events-none fixed inset-x-0 top-0 z-50 h-1 overflow-hidden print:hidden"
  >
    <div class="h-full origin-left muat-halaman bg-karbon"></div>
  </div>
{/if}
