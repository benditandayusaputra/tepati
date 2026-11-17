<script lang="ts">
  import { encode } from 'uqr';

  interface Props {
    text: string;
    label: string;
  }

  let { text, label }: Props = $props();
  const QUIET_ZONE = 4;
  let matrix = $derived(encode(text, { ecc: 'L', border: QUIET_ZONE }));
  let path = $derived(
    matrix.data
      .flatMap((row, y) => row.map((isDark, x) => (isDark ? `M${x} ${y}h1v1h-1z` : '')))
      .join(''),
  );
</script>

<svg
  role="img"
  aria-label={label}
  viewBox="0 0 {matrix.size} {matrix.size}"
  class="aspect-square w-full max-w-72 bg-putih"
  shape-rendering="crispEdges"
>
  <rect width={matrix.size} height={matrix.size} fill="white" />
  <path d={path} fill="black" />
</svg>
