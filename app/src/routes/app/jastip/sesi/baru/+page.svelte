<script lang="ts">
  import { goto } from '$app/navigation';
  import { zoneLabel } from '#lib/domain/zones.ts';
  import FormSesi from '#lib/features/jastip/FormSesi.svelte';
  import { SessionForm } from '#lib/features/jastip/session-form.svelte.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const form = new SessionForm();
  const action = new ActionState();
  let timezone = $derived(data.organization?.timezone ?? 'Asia/Jakarta');

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run<{ id: string }>({
      method: 'POST',
      path: '/jastip/sessions',
      body: form.body(timezone),
      onDone: (created) => goto(`/app/jastip/sesi/${created.id}`),
    });
  }
</script>

<svelte:head>
  <title>Buat sesi jastip: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Buat sesi jastip</h1>
<p class="mt-1 text-tinta-redup">Semua jam dalam zona {zoneLabel(timezone)}.</p>
<div class="mt-6">
  <FormSesi {form} {action} submitLabel="Simpan draf sesi" onsubmit={submit} />
</div>
