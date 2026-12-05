<script lang="ts">
  import type { Snippet } from 'svelte';
  import { afterNavigate } from '$app/navigation';
  import { page } from '$app/state';
  import BilahSamping from '#lib/features/navigasi/BilahSamping.svelte';
  import KepalaAplikasi from '#lib/features/navigasi/KepalaAplikasi.svelte';
  import LembarLainnya from '#lib/features/navigasi/LembarLainnya.svelte';
  import {
    currentPlace,
    isMenuPage,
    NAVIGATION,
    pageTitleOf,
    ROLE_LABEL,
  } from '#lib/features/navigasi/roles.ts';
  import { INBOX_PATH } from '#lib/features/pemberitahuan/inbox.ts';
  import AjakanPasang from '#lib/features/pwa/AjakanPasang.svelte';
  import { provideOutbox } from '#lib/offline/outbox.svelte.ts';
  import NavAplikasi from '#lib/ui/NavAplikasi.svelte';
  import type { LayoutData } from './$types';

  let { data, children }: { data: LayoutData; children: Snippet } = $props();
  const HOME_PATH = '/app';
  const outbox = provideOutbox();
  let isMoreOpen = $state(false);
  let pageTitle = $state('');

  afterNavigate(() => {
    pageTitle = pageTitleOf(document.title);
  });

  let navigation = $derived(NAVIGATION[data.role]);
  let place = $derived(currentPlace(navigation.groups, page.url.pathname));
  let backHref = $derived(
    isMenuPage(place, page.url.pathname) ? null : (place?.item.href ?? HOME_PATH),
  );
  let workspaceName = $derived(data.organization?.name ?? 'Daftarkan usaha');
  let workspaceHint = $derived(
    data.organization
      ? `Ruang kerja ${ROLE_LABEL[data.role].toLowerCase()}`
      : 'Buka toko, titip jual, atau jastip',
  );
  let workspaceHref = $derived(data.organization ? '/app/usaha' : '/app/usaha/baru');

  $effect(() => {
    void outbox.load().then(() => outbox.flush());
    const flush = () => void outbox.flush();
    window.addEventListener('online', flush);
    return () => window.removeEventListener('online', flush);
  });
</script>

<div class="contents print:hidden">
  <BilahSamping
    groups={navigation.groups}
    currentHref={place?.item.href}
    {workspaceName}
    {workspaceHref}
    {workspaceHint}
  />
</div>
<div class="min-h-dvh pb-28 laptop:pb-0 laptop:pl-[264px] print:min-h-0 print:pb-0 print:pl-0">
  <div class="contents print:hidden">
    <KepalaAplikasi
      {place}
      {backHref}
      {pageTitle}
      waiting={outbox.waiting}
      fullName={data.user.fullName}
      email={data.user.email}
      {workspaceName}
      {workspaceHref}
      avatarFileID={data.user.avatarFileID}
      notificationPreview={data.notificationPreview}
      isInboxCurrent={page.url.pathname === INBOX_PATH}
    />
  </div>
  <main
    class="mx-auto max-w-[1200px] px-4 py-5 laptop:px-[clamp(24px,3vw,40px)] laptop:py-[clamp(20px,3vw,32px)] print:max-w-none print:p-0"
  >
    <div class="contents print:hidden"><AjakanPasang /></div>
    {@render children()}
  </main>
</div>
<div class="contents print:hidden">
  <NavAplikasi
    label="Navigasi utama"
    items={navigation.primary}
    currentHref={place?.item.href}
    onMore={() => (isMoreOpen = true)}
  />
</div>
<LembarLainnya groups={navigation.groups} currentHref={place?.item.href} bind:isOpen={isMoreOpen} />
