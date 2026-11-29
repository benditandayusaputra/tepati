<script lang="ts">
  import type { NotificationPreview } from '#lib/features/pemberitahuan/preview.ts';
  import Lonceng from '#lib/features/tugas/Lonceng.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Merek from '#lib/ui/Merek.svelte';
  import TombolKembali from '#lib/ui/TombolKembali.svelte';
  import MenuAkun from './MenuAkun.svelte';
  import type { CurrentPlace } from './roles.ts';

  interface Props {
    place: CurrentPlace | null;
    backHref: string | null;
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
    waiting,
    fullName,
    email,
    workspaceName,
    workspaceHref,
    avatarFileID,
    notificationPreview,
    isInboxCurrent,
  }: Props = $props();
</script>

<header
  class="sticky top-0 z-10 flex min-h-16 items-center gap-3 border-b border-garis-tipis bg-lembar px-4 laptop:px-8"
>
  {#if backHref}
    <TombolKembali fallbackHref={backHref} />
  {/if}
  <div class="laptop:hidden"><Merek href="/app" /></div>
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
        <li class="truncate font-bold">
          <a href={place.item.href} class="text-tinta no-underline">
            {place.item.label}
          </a>
        </li>
      </ol>
    </nav>
  {/if}
  <div class="ml-auto flex items-center gap-1.5">
    {#if waiting > 0}
      <a
        href="/app/antrean"
        class="inline-flex min-h-11 items-center rounded-kontrol bg-salinan-jastip px-3 text-kecil font-bold text-cap-kuning no-underline"
        >Antrean {waiting}</a
      >
    {/if}
    <Lonceng preview={notificationPreview} isCurrent={isInboxCurrent} />
    <MenuAkun {fullName} {email} {workspaceName} {workspaceHref} {avatarFileID} />
  </div>
</header>
