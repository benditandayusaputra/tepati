<script lang="ts">
  interface Props {
    label: string;
    value: string;
    isStrong?: boolean;
  }

  let { label, value, isStrong = false }: Props = $props();
</script>

<div class="flex justify-between gap-3 {isStrong ? 'font-semibold' : ''}">
  <span>{label}</span><span>{value}</span>
</div>
