<script lang="ts">
  import type { AppNotification } from '#lib/features/titip/records.ts';
  import Tombol from '#lib/ui/Tombol.svelte';

  interface Props {
    notification: AppNotification | null;
    onDismiss: () => void;
  }

  let { notification, onDismiss }: Props = $props();
</script>

{#if notification}
  <div
    role="alert"
    class="flex flex-wrap items-center justify-between gap-3 bg-cap-merah px-4 py-3 text-putih shadow-angkat laptop:px-8"
  >
    <span class="font-bold">{notification.title}</span>
    <span class="flex gap-2">
      <Tombol href={notification.link} variant="garis">Lihat</Tombol>
      <Tombol variant="garis" onclick={onDismiss}>Tutup</Tombol>
    </span>
  </div>
{/if}
