<script lang="ts">
  import GrafikGaris from '#lib/ui/GrafikGaris.svelte';
  import { untrack } from 'svelte';
  import { LABELS, RANGE_LABELS } from './labels';
  import PilihanSegmen from './PilihanSegmen.svelte';
  import { dailyPoints, MONTH_DAYS, WEEK_DAYS } from './series';
  import type { DayValues, MetricList } from './types';

  interface Props {
    days: DayValues[];
    metrics: MetricList;
    emptyMessage: string;
  }

  let { days, metrics, emptyMessage }: Props = $props();

  const RANGES = [
    { key: String(WEEK_DAYS), label: RANGE_LABELS.week },
    { key: String(MONTH_DAYS), label: RANGE_LABELS.month },
  ];

  let metricKey: string = $state(untrack(() => metrics[0].key));
  let rangeKey = $state(String(MONTH_DAYS));
  let metric = $derived(metrics.find((entry) => entry.key === metricKey) ?? metrics[0]);
  let options = $derived(metrics.map((entry) => ({ key: entry.key, label: entry.label })));
  let points = $derived(dailyPoints(days.slice(-Number(rangeKey)), metric));
</script>

{#snippet controls()}
  <PilihanSegmen label={LABELS.show} {options} bind:selected={metricKey} />
  <PilihanSegmen label={LABELS.range} options={RANGES} bind:selected={rangeKey} />
{/snippet}

<GrafikGaris
  title={metric.title}
  {points}
  formatValue={metric.format}
  labelHeader={LABELS.dateHeader}
  valueHeader={metric.label}
  {emptyMessage}
  {controls}
/>
