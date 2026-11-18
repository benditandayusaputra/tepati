<script lang="ts">
  import { formatDateInZone } from '#lib/domain/zones.ts';
  import Bintang from './Bintang.svelte';
  import { ratingValue, RATING_SCALE } from './labels';
  import type { PublicReview, Rating } from './types';

  interface Props {
    rating: Rating | null;
    reviews: PublicReview[];
  }

  let { rating, reviews }: Props = $props();
  const ZONE = 'Asia/Jakarta';
</script>

<section
  aria-labelledby="ulasan-jastiper"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5"
>
  <h2 id="ulasan-jastiper" class="text-judul-kartu font-bold">Ulasan</h2>
  <p class="text-kecil angka">
    {rating
      ? `Rating ${ratingValue(rating.average_tenths)} dari ${RATING_SCALE} dari ${rating.count} ulasan`
      : 'Rating tampil setelah 3 ulasan.'}
  </p>
  <ul class="flex flex-col divide-y divide-garis-tipis">
    {#each reviews as review, index (index)}
      <li class="flex flex-col gap-1 py-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <Bintang rating={review.rating} />
          <span class="text-kecil text-tinta-redup"
            >{formatDateInZone(review.created_at, ZONE)}</span
          >
        </div>
        {#if review.comment}<p>{review.comment}</p>{/if}
        {#if review.reply}
          <p class="text-kecil">
            <span class="font-semibold">Balasan jastiper:</span>
            {review.reply}
          </p>
        {/if}
      </li>
    {:else}
      <li class="py-3 text-kecil text-tinta-redup">Belum ada ulasan.</li>
    {/each}
  </ul>
</section>
