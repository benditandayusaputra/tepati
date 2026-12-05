<script lang="ts">
  import CariJastip from '#lib/features/cari/CariJastip.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<CariJastip sessions={data.sessions} filterValues={data.filters} isSignedIn={data.isSignedIn} />
