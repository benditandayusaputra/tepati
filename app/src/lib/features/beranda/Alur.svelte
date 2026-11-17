<script lang="ts">
  import LangkahAlur from './LangkahAlur.svelte';
  import { FLOW_LABELS, FLOWS, type FlowKind } from './steps';

  const KINDS: FlowKind[] = ['jual', 'jastip'];
  let selected: FlowKind = $state('jual');
  let tabs: HTMLButtonElement[] = $state([]);

  function onKeydown(event: KeyboardEvent) {
    if (event.key !== 'ArrowRight' && event.key !== 'ArrowLeft') return;
    event.preventDefault();
    const next = KINDS[(KINDS.indexOf(selected) + 1) % KINDS.length]!;
    selected = next;
    tabs[KINDS.indexOf(next)]?.focus();
  }
</script>

<section id="alur" aria-labelledby="judul-alur" class="wadah pt-[clamp(43px,7vw,72px)] pb-6">
  <div class="flex flex-wrap items-end justify-between gap-6">
    <div class="max-w-[620px]">
      <h2 id="judul-alur" class="text-[36px] leading-[44px] font-extrabold tracking-[-0.01em]">
        Alurnya, dari sepakat sampai pembukuan
      </h2>
      <p class="mt-3 text-[17px] leading-[26px] text-tinta-redup">
        Setiap langkah meninggalkan bukti yang disetujui dua pihak. Pilih jenis kerja samanya.
      </p>
    </div>
    <div
      role="tablist"
      aria-label="Jenis alur"
      tabindex="-1"
      class="flex gap-1 rounded-ikon border-[1.5px] border-garis-tipis bg-lembar p-1"
      onkeydown={onKeydown}
    >
      {#each KINDS as kind, index (kind)}
        <button
          bind:this={tabs[index]}
          type="button"
          role="tab"
          id="tab-{kind}"
          aria-selected={selected === kind}
          aria-controls="panel-alur"
          tabindex={selected === kind ? 0 : -1}
          class="min-h-11 rounded-[9px] px-5 text-[15px] font-bold {selected === kind
            ? 'bg-karbon text-putih'
            : 'text-tinta-redup'}"
          onclick={() => (selected = kind)}
        >
          {FLOW_LABELS[kind]}
        </button>
      {/each}
    </div>
  </div>
  <div id="panel-alur" role="tabpanel" aria-labelledby="tab-{selected}" class="mt-10">
    <ol>
      {#each FLOWS[selected] as step, index (`${selected}-${step.title}`)}
        <LangkahAlur
          {step}
          kind={selected}
          number={index + 1}
          isLast={index === FLOWS[selected].length - 1}
        />
      {/each}
    </ol>
  </div>
</section>
