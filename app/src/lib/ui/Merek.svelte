<script lang="ts">
  interface Props {
    href?: string;
    isInverse?: boolean;
  }

  let { href = '/', isInverse = false }: Props = $props();
</script>

<a
  {href}
  class="flex items-center gap-2.5 no-underline {isInverse
    ? 'text-putih'
    : 'text-tinta'} hover:text-current"
>
  <svg width="30" height="30" viewBox="0 0 30 30" aria-hidden="true">
    <rect
      x="8"
      y="8"
      width="19"
      height="19"
      rx="2"
      class="fill-salinan-jual stroke-cap-magenta"
      stroke-width="1.5"
    />
    <rect
      x="3"
      y="3"
      width="19"
      height="19"
      rx="2"
      class="fill-lembar stroke-tinta"
      stroke-width="1.5"
    />
    <path
      d="M7 10h11M7 14h11M7 18h6"
      class="stroke-karbon"
      stroke-width="1.5"
      stroke-linecap="round"
    />
  </svg>
  <span class="text-judul font-extrabold tracking-[-0.02em]">Tepati</span>
</a>
