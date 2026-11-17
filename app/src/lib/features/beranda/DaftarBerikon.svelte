<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconPoint } from './points';

  interface Props {
    id: string;
    title: string;
    points: IconPoint[];
    variant: 'masalah' | 'percaya';
  }

  let { id, title, points, variant }: Props = $props();

  const VARIANTS = {
    masalah: {
      heading: 'text-[28px] leading-9',
      grid: 'mt-8 grid-cols-[repeat(auto-fit,minmax(260px,1fr))] gap-7',
      tile: 'bg-salinan-jual text-cap-magenta',
      padding: 'py-[clamp(33px,6vw,56px)]',
    },
    percaya: {
      heading: 'text-judul-bagian',
      grid: 'mt-9 grid-cols-[repeat(auto-fit,minmax(min(300px,100%),1fr))] gap-x-10 gap-y-8',
      tile: 'bg-karbon-lembut text-karbon',
      padding: 'jarak-bagian',
    },
  };
  let style = $derived(VARIANTS[variant]);
</script>

<section id={variant === 'percaya' ? 'percaya' : undefined} aria-labelledby={id} class="bg-lembar">
  <div class="wadah {style.padding}">
    <h2 {id} class="max-w-[640px] font-extrabold {style.heading}">{title}</h2>
    <ul class="grid {style.grid}">
      {#each points as point (point.title)}
        <li class="flex gap-4">
          <span
            class="flex size-12 flex-none items-center justify-center rounded-ikon {style.tile}"
          >
            <Ikon name={point.icon} size={24} />
          </span>
          <div>
            <h3 class="text-besar leading-[26px] font-bold">{point.title}</h3>
            <p class="mt-1.5 text-[15px] leading-[23px] text-tinta-redup">{point.body}</p>
          </div>
        </li>
      {/each}
    </ul>
  </div>
</section>
