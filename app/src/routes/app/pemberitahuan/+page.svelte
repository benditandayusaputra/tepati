<script lang="ts">
  import { isServerFailure, retryToast } from '#lib/domain/feedback.ts';
  import { emptyMessageOf, inboxHref, olderHref } from '#lib/features/pemberitahuan/inbox.ts';
  import ItemPemberitahuan from '#lib/features/pemberitahuan/ItemPemberitahuan.svelte';
  import { markOpenedRead } from '#lib/features/pemberitahuan/read.ts';
  import SaringPemberitahuan from '#lib/features/pemberitahuan/SaringPemberitahuan.svelte';
  import { ActionState, type ActionRequest } from '#lib/features/titip/action.svelte.ts';
  import type { AppNotification } from '#lib/features/titip/records.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();
  const toasts = useToasts();
  let inbox = $derived(data.inbox);
  let timezone = $derived(data.organization?.timezone ?? '');
  let isFirstAllPage = $derived(inbox.filter === 'semua' && !data.isOlderPage);

  async function run(request: ActionRequest<unknown>) {
    const isDone = await action.run(request);
    if (!isDone && isServerFailure(action)) {
      toasts.show(retryToast(action.error, () => void run(request)));
    }
  }

  function markOne(item: AppNotification) {
    void run({ method: 'POST', path: `/notifications/${item.id}/read` });
  }

  function markAllRead() {
    void run({
      method: 'POST',
      path: '/notifications/read-all',
      onDone: () => {
        toasts.show({ tone: 'berhasil', message: 'Semua pemberitahuan ditandai dibaca.' });
      },
    });
  }
</script>

<svelte:head>
  <title>Pemberitahuan: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-end justify-between gap-3">
  <div class="flex items-start gap-2">
    <a
      href="/app"
      aria-label="Kembali"
      class="-ml-2 inline-flex min-h-11 min-w-11 flex-none items-center justify-center rounded-kontrol text-tinta no-underline hover:bg-karbon-lembut"
    >
      <Ikon name="kembali" />
    </a>
    <div>
      <h1 class="text-judul font-extrabold">Pemberitahuan</h1>
      <p class="mt-1 text-tinta-redup angka">
        {inbox.unread > 0 ? `${inbox.unread} belum dibaca` : 'Semua sudah dibaca.'}
      </p>
    </div>
  </div>
  {#if inbox.unread > 0}
    <Tombol variant="garis" isBusy={action.isBusy} onclick={markAllRead}>
      Tandai semua dibaca
    </Tombol>
  {/if}
</div>
{#if action.error && !isServerFailure(action)}
  <p role="alert" class="mt-3 text-kecil font-semibold text-cap-merah">{action.error}</p>
{/if}

<div class="mt-5">
  <SaringPemberitahuan selected={inbox.filter} unread={inbox.unread} />
</div>

{#if inbox.items.length === 0}
  <div class="mt-4">
    <KeadaanKosong icon="lonceng" message={emptyMessageOf(inbox.filter)}>
      {#if isFirstAllPage}
        <Tombol variant="garis" href="/app/pengaturan/pemberitahuan">
          Atur pemberitahuan dorong
        </Tombol>
      {:else}
        <Tombol variant="garis" href={inboxHref('semua')}>Lihat semua</Tombol>
      {/if}
    </KeadaanKosong>
  </div>
{:else}
  <ul aria-label="Daftar pemberitahuan" class="mt-4 flex flex-col gap-2">
    {#each inbox.items as item (item.id)}
      <ItemPemberitahuan
        {item}
        {timezone}
        isBusy={action.isBusy}
        onOpen={markOpenedRead}
        onMarkRead={markOne}
      />
    {/each}
  </ul>
{/if}

{#if data.isOlderPage || inbox.has_more}
  <div class="mt-5 flex flex-wrap gap-3">
    {#if data.isOlderPage}
      <Tombol variant="garis" href={inboxHref(inbox.filter)}>Kembali ke yang terbaru</Tombol>
    {/if}
    {#if inbox.has_more}
      <Tombol variant="garis" href={olderHref(inbox.filter, inbox.next_cursor)}>
        Lihat yang lebih lama
      </Tombol>
    {/if}
  </div>
{/if}
