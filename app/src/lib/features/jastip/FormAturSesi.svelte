<script lang="ts">
  import { isoToLocalInput, localToISO } from '#lib/domain/zones.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import { untrack } from 'svelte';
  import type { JastipSession } from './types';

  interface Props {
    session: JastipSession;
    onSaved: () => void;
  }

  let { session, onSaved }: Props = $props();

  const LABELS = {
    heading: 'Yang bisa diubah setelah sesi dibuka',
    description: 'Deskripsi',
    deadline: 'Batas pesan',
    deadlineHint: 'Hanya bisa diperpanjang, paling lambat saat belanja mulai.',
    orderQuota: 'Kuota pesanan',
    unitQuota: 'Kuota unit',
    locked:
      'Jadwal belanja, upah jasa, ongkir, dan skema bayar terkunci setelah sesi dibuka. Bila jadwal tidak bisa dipenuhi, batalkan sesi.',
    submit: 'Simpan perubahan',
    saved: 'Perubahan sesi disimpan.',
  };
  const MAX_DESCRIPTION = 1000;
  const MAX_ORDER_QUOTA = 200;
  const MAX_UNIT_QUOTA = 2000;

  const action = new ActionState();
  const toasts = useToasts();
  const initial = untrack(() => session);
  let description = $state(initial.description);
  let deadline = $state(isoToLocalInput(initial.order_deadline, initial.timezone));
  let orderQuota = $state<number | null>(initial.order_quota);
  let unitQuota = $state<number | null>(initial.unit_quota);

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: `/jastip/sessions/${session.id}/adjust`,
      body: {
        description,
        order_deadline: localToISO(deadline, session.timezone),
        order_quota: orderQuota ?? 0,
        unit_quota: unitQuota ?? 0,
      },
      onDone: () => {
        toasts.show({ tone: 'berhasil', message: LABELS.saved });
        onSaved();
      },
    });
  }
</script>

<form class="flex flex-col gap-4 rounded-kartu bg-lembar p-4 laptop:p-5" onsubmit={submit}>
  <h2 class="text-judul-kartu font-bold">{LABELS.heading}</h2>
  <p class="text-kecil text-tinta-redup">{LABELS.locked}</p>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <IsianPanjang
    label={LABELS.description}
    name="description"
    maxlength={MAX_DESCRIPTION}
    bind:value={description}
    error={action.fields.description}
  />
  <Isian
    label={LABELS.deadline}
    name="order_deadline"
    type="datetime-local"
    required
    hint={LABELS.deadlineHint}
    bind:value={deadline}
    error={action.fields.order_deadline}
  />
  <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
    <Isian
      label={LABELS.orderQuota}
      name="order_quota"
      type="number"
      min={initial.order_quota}
      max={MAX_ORDER_QUOTA}
      bind:value={orderQuota}
      error={action.fields.order_quota}
    />
    <Isian
      label={LABELS.unitQuota}
      name="unit_quota"
      type="number"
      min={initial.unit_quota}
      max={MAX_UNIT_QUOTA}
      bind:value={unitQuota}
      error={action.fields.unit_quota}
    />
  </div>
  <Tombol type="submit" isBusy={action.isBusy}>{LABELS.submit}</Tombol>
</form>
