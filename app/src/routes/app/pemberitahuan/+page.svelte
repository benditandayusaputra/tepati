<script lang="ts">
  import { goto } from '$app/navigation';
  import { formatDate } from '#lib/domain/dates.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import type { AppNotification } from '#lib/features/titip/records.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();

  async function open(item: AppNotification) {
    if (!item.read_at) await action.run({ method: 'POST', path: `/notifications/${item.id}/read` });
    await goto(item.link);
  }
</script>

<svelte:head>
  <title>Pemberitahuan: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Pemberitahuan</h1>
  {#if data.inbox.unread > 0}
    <Tombol
      variant="garis"
      isBusy={action.isBusy}
      onclick={() => action.run({ method: 'POST', path: '/notifications/read-all' })}
    >
      Tandai semua dibaca
    </Tombol>
  {/if}
</div>

{#if data.inbox.items.length === 0}
  <p class="mt-6 rounded-kontrol bg-lembar p-4 text-tinta-redup">Belum ada pemberitahuan.</p>
{:else}
  <ul class="mt-6 flex flex-col gap-2">
    {#each data.inbox.items as item (item.id)}
      <li>
        <button
          type="button"
          onclick={() => open(item)}
          class="flex min-h-11 w-full flex-col items-start gap-0.5 rounded-kontrol p-3 text-left {item.read_at
            ? 'bg-lembar'
            : 'bg-karbon-lembut'}"
        >
          <span class="font-semibold">{item.title}</span>
          <span class="text-kecil text-tinta-redup"
            >{formatDate(item.created_at)}{item.read_at ? '' : ', belum dibaca'}</span
          >
        </button>
      </li>
    {/each}
  </ul>
{/if}
