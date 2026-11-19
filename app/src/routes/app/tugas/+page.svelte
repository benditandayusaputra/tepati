<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import { isFiltered, rowsOf } from '#lib/domain/daftar.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import { TASK_FIELDS, TASKS_EMPTY } from '#lib/features/daftar/tugas.ts';
  import KotakTugas from '#lib/features/tugas/KotakTugas.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/tugas';
</script>

<svelte:head>
  <title>Kotak Tugas: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Kotak Tugas"
  icon="catat"
  illustration="IL-01"
  tone="umum"
  description={`${data.inbox.open_count} hal menunggu tindakan Anda, diurutkan dari tenggat terdekat.`}
/>

<div class="mt-5 flex flex-col gap-5">
  <SaringDaftar label="Tugas" fields={TASK_FIELDS} values={data.filters} clearHref={PATH} />
  <IsiDaftar
    result={rowsOf(data.tasks)}
    empty={TASKS_EMPTY}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
  >
    {#snippet content(tasks)}
      <KotakTugas {tasks} serverTime={data.inbox.server_time} />
    {/snippet}
  </IsiDaftar>
</div>
