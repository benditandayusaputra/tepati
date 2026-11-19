<script lang="ts">
  import { photoSrc } from '#lib/features/cari/search.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

  interface Props {
    name: string;
    photoIDs: string[];
  }

  let { name, photoIDs }: Props = $props();
  let shown = $state(0);
  let isOpen = $state(false);

  function open(index: number) {
    shown = index;
    isOpen = true;
  }

  function step(offset: number) {
    shown = (shown + offset + photoIDs.length) % photoIDs.length;
  }
</script>

<ul class="grid grid-cols-2 gap-2 tablet:grid-cols-4">
  {#each photoIDs as photo, index (photo)}
    <li class={index === 0 ? 'col-span-2 row-span-2' : ''}>
      <button
        type="button"
        class="group block size-full overflow-hidden rounded-kartu bg-karbon-lembut"
        aria-label="Perbesar foto {index + 1} dari {photoIDs.length}"
        onclick={() => open(index)}
      >
        <img
          src={photoSrc(photo)}
          alt=""
          loading="lazy"
          class="aspect-[4/3] size-full object-cover transition duration-300 group-hover:scale-105 motion-reduce:transition-none"
        />
      </button>
    </li>
  {/each}
</ul>

<Dialog title="Foto {shown + 1} dari {photoIDs.length}" bind:isOpen>
  {@const current = photoIDs[shown]}
  {#if current}
    <img
      src={photoSrc(current)}
      alt="Foto {shown + 1} {name}"
      class="mt-3 max-h-[60dvh] w-full rounded-kartu bg-karbon-lembut object-contain"
    />
  {/if}
  {#if photoIDs.length > 1}
    <div class="mt-3 flex justify-between gap-2">
      <Tombol variant="garis" onclick={() => step(-1)}>
        <Ikon name="kembali" size={18} />Sebelumnya
      </Tombol>
      <Tombol variant="garis" onclick={() => step(1)}>Berikutnya</Tombol>
    </div>
  {/if}
</Dialog>
