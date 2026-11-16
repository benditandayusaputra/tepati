<script lang="ts">
  import type { StampColor, StampMotion } from './types';

  interface Props {
    text: string;
    label: string;
    color?: StampColor;
    motion?: StampMotion;
  }

  let { text, label, color = 'hijau', motion = 'diam' }: Props = $props();

  const COLORS: Record<StampColor, string> = {
    hijau: 'border-cap-hijau text-cap-hijau',
    merah: 'border-cap-merah text-cap-merah',
    kuning: 'border-cap-kuning text-cap-kuning',
    magenta: 'border-cap-magenta text-cap-magenta',
  };

  const MOTIONS: Record<StampMotion, string> = {
    diam: '',
    jatuh: 'cap-jatuh',
    'jatuh-tunda': 'cap-jatuh-tunda',
  };
</script>

<div
  role="img"
  aria-label={label}
  class="inline-block -rotate-6 rounded-cap border-4 border-double px-2.5 py-1 font-sans text-lg font-extrabold tracking-[0.08em] {COLORS[
    color
  ]} {MOTIONS[motion]}"
>
  {text}
</div>
