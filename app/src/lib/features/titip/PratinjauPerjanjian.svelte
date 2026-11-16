<script lang="ts">
  import type { AgreementText } from './types';

  interface Props {
    text: AgreementText;
    heading?: string;
  }

  let { text, heading = 'Pratinjau perjanjian' }: Props = $props();
  const id = $props.id();
</script>

<section aria-labelledby={id} class="rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 {id} class="text-judul-kartu font-bold">{heading}</h2>
  <h3 class="mt-4 font-bold">Ringkasan mudah</h3>
  <ul class="mt-2 flex list-disc flex-col gap-1 pl-5">
    {#each text.summary as point (point)}
      <li>{point}</li>
    {/each}
  </ul>
  <details class="mt-4">
    <summary class="min-h-11 cursor-pointer py-2 font-semibold">Baca seluruh pasal</summary>
    <div class="flex flex-col gap-3">
      {#each text.clauses as clause (clause.heading)}
        <section>
          <h4 class="font-bold">{clause.heading}</h4>
          {#each clause.paragraphs as paragraph (paragraph)}
            <p class="mt-1 text-kecil">{paragraph}</p>
          {/each}
        </section>
      {/each}
    </div>
  </details>
</section>
