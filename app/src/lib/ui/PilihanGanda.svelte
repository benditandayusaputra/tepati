<script lang="ts">
  interface Option {
    value: string;
    label: string;
  }

  interface Props {
    legend: string;
    name: string;
    options: Option[];
    selected: string[];
    error?: string;
  }

  let { legend, name, options, selected, error }: Props = $props();
</script>

<fieldset class="flex flex-col gap-1">
  <legend class="mb-1 text-kecil font-semibold">{legend}</legend>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-x-4 tablet:grid-cols-2">
    {#each options as option (option.value)}
      <label class="flex min-h-11 items-center gap-3 text-kecil">
        <input
          type="checkbox"
          {name}
          value={option.value}
          checked={selected.includes(option.value)}
          class="size-5 flex-none accent-karbon"
        />
        <span>{option.label}</span>
      </label>
    {/each}
  </div>
  {#if error}
    <p class="text-[13px] leading-[18px] font-semibold text-cap-merah">{error}</p>
  {/if}
</fieldset>
