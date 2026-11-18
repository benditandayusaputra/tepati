<script lang="ts">
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import { menuSections } from './ringkasan';
  import type { Book } from './types';

  interface Props {
    role: Book['role'];
  }

  let { role }: Props = $props();
  let sections = $derived(menuSections(role));
</script>

<nav aria-label="Menu buku" class="flex flex-col gap-5">
  {#each sections as section (section.key)}
    <section aria-labelledby="menu-{section.key}">
      <h2 id="menu-{section.key}" class="text-judul-kartu font-bold">{section.title}</h2>
      <ul class="mt-3 flex flex-wrap gap-2.5">
        {#each section.links as link (link.href)}
          <li class="flex flex-[1_1_16rem]">
            <a
              href={link.href}
              class="flex min-h-11 w-full items-center gap-3 rounded-kontrol bg-lembar p-3.5 no-underline"
            >
              <IkonTile name={link.icon} />
              <span class="flex flex-col">
                <span class="font-semibold">{link.label}</span>
                <span class="text-kecil text-tinta-redup">{link.hint}</span>
              </span>
            </a>
          </li>
        {/each}
      </ul>
    </section>
  {/each}
</nav>
