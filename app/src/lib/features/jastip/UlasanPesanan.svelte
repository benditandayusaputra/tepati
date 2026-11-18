<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Bintang from './Bintang.svelte';
  import PilihBintang from './PilihBintang.svelte';
  import type { JastipOrder } from './types';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();

  const LABELS = {
    heading: 'Ulasan',
    give: 'Beri ulasan',
    comment: 'Ulasan',
    send: 'Kirim ulasan',
    edit: 'Ubah ulasan',
    save: 'Simpan ulasan',
    editHint: 'Ulasan bisa diubah 7 hari setelah dikirim.',
    mine: 'Ulasan Anda',
    theirs: 'Ulasan pemesan',
    reply: 'Balasan jastiper',
    replyField: 'Balasan',
    sendReply: 'Kirim balasan',
    sent: 'Ulasan terkirim.',
    saved: 'Ulasan disimpan.',
    replied: 'Balasan terkirim.',
  };
  const MAX_TEXT = 500;

  const action = new ActionState();
  const toasts = useToasts();
  let review = $derived(order.review);
  let isEditing = $state(false);
  let rating = $state(0);
  let comment = $state('');
  let reply = $state('');
  let isFormShown = $derived(
    order.is_buyer && (isEditing || (!review && order.actions.can_review)),
  );
  let reviewHint = $derived.by(() => {
    if (review) return LABELS.editHint;
    const until = order.actions.review_until;
    return until
      ? `Bisa diulas sampai ${formatDateTimeInZone(until, order.session.timezone)}.`
      : '';
  });

  function startEdit() {
    rating = review?.rating ?? 0;
    comment = review?.comment ?? '';
    isEditing = true;
  }

  function post(path: string, body: unknown, message: string) {
    void action.run({
      method: 'POST',
      path: `/jastip/orders/${order.id}/${path}`,
      body,
      onDone: () => {
        isEditing = false;
        toasts.show({ tone: 'berhasil', message });
      },
    });
  }

  function submitReview(event: SubmitEvent) {
    event.preventDefault();
    post('review', { rating, comment }, review ? LABELS.saved : LABELS.sent);
  }

  function submitReply(event: SubmitEvent) {
    event.preventDefault();
    post('review/reply', { reply }, LABELS.replied);
  }
</script>

{#if review || isFormShown}
  <section aria-labelledby="ulasan" class="flex flex-col gap-3 rounded-kartu bg-lembar p-5">
    <h2 id="ulasan" class="text-judul-kartu font-bold">{LABELS.heading}</h2>
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    {#if isFormShown}
      <form class="flex flex-col gap-3" onsubmit={submitReview}>
        <h3 class="font-bold">{review ? LABELS.edit : LABELS.give}</h3>
        <PilihBintang name="rating" bind:value={rating} />
        <IsianPanjang
          label={LABELS.comment}
          name="comment"
          maxlength={MAX_TEXT}
          hint={reviewHint}
          bind:value={comment}
        />
        <Tombol type="submit" isBusy={action.isBusy}>{review ? LABELS.save : LABELS.send}</Tombol>
      </form>
    {:else if review}
      <div class="flex flex-col gap-2">
        <h3 class="font-bold">{order.is_buyer ? LABELS.mine : LABELS.theirs}</h3>
        <Bintang rating={review.rating} />
        {#if review.comment}<p>{review.comment}</p>{/if}
        {#if review.reply}
          <p class="text-kecil">
            <span class="font-semibold">{LABELS.reply}:</span>
            {review.reply}
          </p>
        {/if}
        {#if order.is_buyer && review.can_edit}
          <Tombol variant="garis" class="w-fit" onclick={startEdit}>{LABELS.edit}</Tombol>
        {/if}
      </div>
      {#if order.actions.can_reply}
        <form class="flex flex-col gap-3" onsubmit={submitReply}>
          <IsianPanjang
            label={LABELS.replyField}
            name="reply"
            required
            maxlength={MAX_TEXT}
            bind:value={reply}
            error={action.fields.reply}
          />
          <Tombol type="submit" isBusy={action.isBusy}>{LABELS.sendReply}</Tombol>
        </form>
      {/if}
    {/if}
  </section>
{/if}
