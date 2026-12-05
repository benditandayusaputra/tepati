<script lang="ts">
  import { afterNavigate } from '$app/navigation';
  import { LOGOUT_PROMPT } from '#lib/features/akun/logout.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';

  interface Props {
    fullName: string;
    email: string;
    workspaceName: string;
    workspaceHref: string;
    avatarFileID: string | null;
  }

  const MENU_AVATAR_SIZE = 28;
  const MENU_ICON_SIZE = 20;
  let { fullName, email, workspaceName, workspaceHref, avatarFileID }: Props = $props();
  const uid = $props.id();
  const confirmation = useConfirmation();
  const menuID = `${uid}-menu-akun`;
  let menu: HTMLElement | undefined = $state();

  afterNavigate(() => {
    if (menu?.matches(':popover-open')) menu.hidePopover();
  });

  let links: { href: string; label: string; icon: IconName }[] = $derived([
    { href: workspaceHref, label: workspaceName, icon: 'toko' },
    { href: '/app/pengaturan', label: 'Pengaturan', icon: 'pengaturan' },
    { href: '/app/pengaturan/keamanan', label: 'Keamanan dan passkey', icon: 'passkey' },
  ]);
  const ROW_CLASS =
    'flex min-h-11 w-full items-center gap-3 rounded-kontrol px-3 text-left font-semibold no-underline hover:bg-kanvas';
</script>

<button
  type="button"
  popovertarget={menuID}
  class="inline-flex min-h-11 items-center gap-2 rounded-kontrol border border-garis-tipis bg-lembar px-3 font-semibold hover:border-tinta"
>
  {#if avatarFileID}
    <img
      src="/api/files/{avatarFileID}"
      alt=""
      width={MENU_AVATAR_SIZE}
      height={MENU_AVATAR_SIZE}
      class="size-7 rounded-full object-cover"
    />
  {:else}
    <Ikon name="akun" size={MENU_ICON_SIZE} />
  {/if}
  <span class="sr-only hp:not-sr-only hp:max-w-[160px] hp:truncate">{fullName}</span>
</button>
<div
  bind:this={menu}
  id={menuID}
  popover
  class="inset-auto top-[68px] right-3 m-0 w-[min(300px,calc(100vw-24px))] rounded-kartu border border-garis-tipis bg-lembar p-2 text-tinta shadow-lembar"
>
  <div class="border-b border-garis-tipis px-3 pt-2 pb-3">
    <p class="truncate font-bold">{fullName}</p>
    <p class="truncate text-kecil text-tinta-redup">{email}</p>
  </div>
  <ul class="flex flex-col gap-0.5 py-2">
    {#each links as link (link.href)}
      <li>
        <a href={link.href} class={ROW_CLASS}>
          <Ikon name={link.icon} size={20} /><span class="truncate">{link.label}</span>
        </a>
      </li>
    {/each}
  </ul>
  <form
    method="POST"
    action="/app/pengaturan?/logout"
    class="border-t border-garis-tipis pt-2"
    onsubmit={confirmation.submitAfterConfirm(LOGOUT_PROMPT)}
  >
    <button type="submit" class="{ROW_CLASS} text-cap-merah">
      <Ikon name="keluar" size={20} />Keluar dari akun
    </button>
  </form>
</div>
