<script lang="ts">
  import { goto } from '$app/navigation';
  import { zoneLabel } from '#lib/domain/zones.ts';
  import FormAturSesi from '#lib/features/jastip/FormAturSesi.svelte';
  import FormSesi from '#lib/features/jastip/FormSesi.svelte';
  import { SessionForm } from '#lib/features/jastip/session-form.svelte.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import { untrack } from 'svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let session = $derived(data.detail.session);
  let isDraft = $derived(session.status === 'DRAFT');
  let back = $derived(`/app/jastip/sesi/${session.id}`);
  const form = new SessionForm();
  form.fill(untrack(() => data.detail.session));
  const action = new ActionState();
  const toasts = useToasts();

  function saveDraft(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'PUT',
      path: `/jastip/sessions/${session.id}`,
      body: form.body(session.timezone),
      onDone: async () => {
        toasts.show({ tone: 'berhasil', message: 'Draf sesi disimpan.' });
        await goto(back);
      },
    });
  }
</script>

<svelte:head>
  <title>Ubah {session.title}: Tepati</title>
</svelte:head>

<div class="flex max-w-3xl flex-col gap-6">
  <div>
    <h1 class="text-judul font-extrabold">{isDraft ? 'Ubah draf sesi' : 'Ubah sesi'}</h1>
    <p class="mt-1 text-tinta-redup">
      {session.title}. Semua jam dalam zona {zoneLabel(session.timezone)}.
    </p>
  </div>
  {#if isDraft}
    <FormSesi {form} {action} submitLabel="Simpan draf" onsubmit={saveDraft} />
  {:else if data.actions.can_adjust}
    <FormAturSesi {session} onSaved={() => goto(back)} />
  {:else}
    <KeadaanKosong message="Sesi ini sudah tidak bisa diubah.">
      <Tombol variant="garis" href={back}>Kembali ke sesi</Tombol>
    </KeadaanKosong>
  {/if}
</div>
