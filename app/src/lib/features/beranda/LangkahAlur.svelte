<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import type { FlowKind, FlowStep } from './steps';

  interface Props {
    step: FlowStep;
    number: number;
    kind: FlowKind;
    isLast: boolean;
  }

  let { step, number, kind, isLast }: Props = $props();
  let isEven = $derived(number % 2 === 0);
  let tone = $derived(
    kind === 'jual' ? 'bg-karbon-lembut text-karbon' : 'bg-salinan-jastip text-cap-kuning',
  );
</script>

<li
  class="relative grid grid-cols-[44px_minmax(0,1fr)] items-start gap-x-4 gap-y-3 pb-8 last:pb-0 tablet:grid-cols-[minmax(0,1fr)_64px_minmax(0,1fr)] tablet:items-center tablet:gap-x-8 tablet:pb-10"
>
  <span
    aria-hidden="true"
    class="absolute top-[22px] bottom-0 left-[22px] w-0.5 -translate-x-1/2 bg-garis-tipis tablet:left-1/2 {number ===
    1
      ? 'tablet:top-1/2'
      : 'tablet:top-0'} {isLast ? 'hidden tablet:bottom-1/2 tablet:block' : ''}"
  ></span>
  <span
    class="relative col-start-1 row-span-2 row-start-1 flex size-11 items-center justify-center justify-self-center rounded-full text-[17px] font-extrabold text-putih shadow-[0_0_0_4px_var(--color-kanvas)] tablet:col-start-2 tablet:row-span-1 tablet:size-13 tablet:text-[19px] tablet:shadow-[0_0_0_6px_var(--color-kanvas)] {isLast
      ? 'bg-cap-hijau'
      : 'bg-karbon'}"
  >
    {number}
  </span>
  <div
    class="col-start-2 row-start-1 w-full tablet:row-start-1 tablet:max-w-[500px] {isEven
      ? 'tablet:col-start-3 tablet:justify-self-start'
      : 'tablet:col-start-1 tablet:justify-self-end'}"
  >
    <div class="flex items-center gap-3">
      <span class="flex size-11 flex-none items-center justify-center rounded-ikon {tone}">
        <Ikon name={step.icon} size={22} />
      </span>
      <h3 class="text-[22px] leading-[30px] font-extrabold">{step.title}</h3>
    </div>
    <p class="mt-2.5 text-kecil font-bold text-karbon">{step.actor}</p>
    <p class="mt-1.5 leading-[25px] text-tinta-redup">{step.body}</p>
    <p
      class="mt-3 inline-flex items-center gap-2 rounded-full px-3.5 py-1.5 text-kecil font-semibold {kind ===
      'jual'
        ? 'bg-salinan-jual'
        : 'bg-salinan-jastip'}"
    >
      <span class={kind === 'jual' ? 'text-cap-magenta' : 'text-cap-kuning'}>
        <Ikon name="segel" size={16} />
      </span>
      Bukti: {step.proof}
    </p>
  </div>
  <div
    class="col-start-2 row-start-2 w-full max-w-[420px] tablet:row-start-1 tablet:max-w-[460px] {isEven
      ? 'tablet:col-start-1 tablet:justify-self-end'
      : 'tablet:col-start-3 tablet:justify-self-start'}"
  >
    <Ilustrasi id={step.art} />
  </div>
</li>
