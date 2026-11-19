<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import type { Snippet } from 'svelte';

  interface Props {
    id: string;
    title: string;
    icon: IconName;
    children: Snippet;
  }

  let { id, title, icon, children }: Props = $props();
</script>

<section
  aria-labelledby={id}
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-md shadow-tinta/10"
>
  <h2 {id} class="flex items-center gap-2.5 text-judul-kartu font-bold">
    <span class="grid size-9 place-items-center rounded-ikon bg-karbon-lembut text-karbon">
      <Ikon name={icon} size={20} />
    </span>
    {title}
  </h2>
  {@render children()}
</section>
