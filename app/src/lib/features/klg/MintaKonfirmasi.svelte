<script lang="ts">
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { challengeText, type Challenge } from './challenge';
  import KodeQr from './KodeQr.svelte';

  interface Props {
    challenge: Challenge;
    isBusy: boolean;
    onSave: (code: string) => void;
    onCancel: () => void;
  }

  let { challenge, isBusy, onSave, onCancel }: Props = $props();
  const CODE_PATTERN = /^\d{8}$/;
  let code = $state('');
  let isComplete = $derived(CODE_PATTERN.test(code.trim()));
  let heading = $state<HTMLHeadingElement>();

  $effect(() => {
    heading?.scrollIntoView({ block: 'start' });
    heading?.focus();
  });

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (isComplete) onSave(code.trim());
  }
</script>

<section
  aria-labelledby="minta-konfirmasi"
  class="flex flex-col items-center gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2
    id="minta-konfirmasi"
    bind:this={heading}
    tabindex="-1"
    class="self-start text-judul-kartu font-bold"
  >
    Konfirmasi Langsung
  </h2>
  <p class="self-start text-kecil">
    Minta penitip memindai kode ini dengan aplikasinya, lalu ketik kode balasan 8 angka. Bisa tanpa
    sinyal.
  </p>
  <KodeQr text={challengeText(challenge)} label="QR tantangan" />
  <form class="flex w-full flex-col gap-3" onsubmit={save}>
    <Isian
      label="Kode balasan 8 angka"
      name="in_person_code"
      inputmode="numeric"
      autocomplete="one-time-code"
      maxlength={8}
      bind:value={code}
    />
    <div class="grid grid-cols-2 gap-3">
      <Tombol variant="garis" onclick={onCancel}>Batal</Tombol>
      <Tombol type="submit" variant="setuju" {isBusy} disabled={!isComplete}
        >Simpan dengan kode</Tombol
      >
    </div>
  </form>
</section>
