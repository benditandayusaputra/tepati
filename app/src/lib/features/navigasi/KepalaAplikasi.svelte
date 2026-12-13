<script lang="ts">
  import type { NotificationPreview } from '#lib/features/pemberitahuan/preview.ts';
  import Lonceng from '#lib/features/tugas/Lonceng.svelte';
  import SpandukMendesak from '#lib/features/tugas/SpandukMendesak.svelte';
  import { NotificationStream } from '#lib/features/tugas/stream.svelte.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Merek from '#lib/ui/Merek.svelte';
  import TombolKembali from '#lib/ui/TombolKembali.svelte';
  import MenuAkun from './MenuAkun.svelte';
  import type { CurrentPlace } from './roles.ts';

  interface Props {
    place: CurrentPlace | null;
    backHref: string | null;
    pageTitle: string;
    waiting: number;
    fullName: string;
    email: string;
    workspaceName: string;
    workspaceHref: string;
    avatarFileID: string | null;
    notificationPreview: NotificationPreview;
    isInboxCurrent: boolean;
  }

  let {
    place,
    backHref,
    pageTitle,
    waiting,
    fullName,
    email,
    workspaceName,
    workspaceHref,
    avatarFileID,
    notificationPreview,
    isInboxCurrent,
  }: Props = $props();
  let subpageTitle = $derived(backHref && pageTitle !== place?.item.label ? pageTitle : '');
  const stream = new NotificationStream();

  $effect(() => stream.start());
</script>

<div class="sticky top-0 z-10">
  <header
    class="flex min-h-16 items-center gap-3 border-b border-garis-tipis bg-lembar px-4 laptop:px-8"
  >
    {#if backHref}
      <TombolKembali fallbackHref={backHref} />
      <p class="min-w-0 truncate text-[15px] font-bold laptop:hidden">{pageTitle}</p>
    {:else}
      <div class="laptop:hidden"><Merek href="/app" /></div>
    {/if}
    {#if place}
      <nav aria-label="Lokasi" class="hidden min-w-0 items-center gap-3 laptop:flex">
        <span
          class="flex size-10 flex-none items-center justify-center rounded-ikon border border-garis-tipis text-karbon"
        >
          <Ikon name={place.item.icon} size={20} />
        </span>
        <ol class="flex min-w-0 items-center gap-2 text-[15px]">
          <li class="text-tinta-redup">{place.group}</li>
          <li aria-hidden="true" class="text-tinta-redup"><Ikon name="panah-kanan" size={16} /></li>
          <li class="truncate {subpageTitle ? '' : 'font-bold'}">
            <a href={place.item.href} class="text-tinta no-underline">
              {place.item.label}
            </a>
          </li>
          {#if subpageTitle}
            <li aria-hidden="true" class="text-tinta-redup">
              <Ikon name="panah-kanan" size={16} />
            </li>
            <li aria-current="page" class="truncate font-bold">{subpageTitle}</li>
          {/if}
        </ol>
      </nav>
    {:else if backHref}
      <p class="hidden min-w-0 truncate text-[15px] font-bold laptop:block">{pageTitle}</p>
    {/if}
    <div class="ml-auto flex items-center gap-1.5">
      {#if waiting > 0}
        <a
          href="/app/antrean"
          class="inline-flex min-h-11 items-center rounded-kontrol bg-salinan-jastip px-3 text-kecil font-bold text-cap-kuning no-underline"
          >Antrean {waiting}</a
        >
      {/if}
      <Lonceng preview={notificationPreview} isCurrent={isInboxCurrent} {stream} />
      <MenuAkun {fullName} {email} {workspaceName} {workspaceHref} {avatarFileID} />
    </div>
  </header>
  <SpandukMendesak notification={stream.urgent} onDismiss={() => stream.dismiss()} />
</div>
