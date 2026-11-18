<script lang="ts">
  import { enhance } from '$app/forms';
  import { isServerFailure } from '#lib/domain/feedback.ts';
  import { toLocalWhatsApp } from '#lib/domain/phone.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import FotoProfil from './FotoProfil.svelte';
  import { submitWithFeedback } from './submit';

  interface Failure {
    message: string;
    errors: Record<string, string>;
    values: Record<string, string>;
    status?: number;
  }

  interface Props {
    fullName: string;
    whatsApp: string;
    avatarFileID: string | null;
    failure?: Failure | null;
  }

  const MAX_NAME_LENGTH = 80;
  let { fullName, whatsApp, avatarFileID, failure = null }: Props = $props();
  const id = $props.id();
  const toasts = useToasts();
  let isSubmitting = $state(false);
  let hasFieldErrors = $derived(Object.keys(failure?.errors ?? {}).length > 0);
</script>

<section aria-labelledby={id} class="flex min-w-0 flex-col gap-5 rounded-kartu bg-lembar p-5">
  <h2 {id} class="text-judul-kartu font-bold">Profil</h2>
  <FotoProfil {avatarFileID} {fullName} />
  <form
    method="POST"
    action="?/profile"
    use:enhance={submitWithFeedback({
      toasts,
      success: 'Profil disimpan.',
      reset: false,
      onBusy: (value) => (isSubmitting = value),
    })}
    class="grid grid-cols-[minmax(0,1fr)] gap-4 hp:grid-cols-2"
  >
    <Isian
      label="Nama lengkap"
      name="full_name"
      autocomplete="name"
      required
      maxlength={MAX_NAME_LENGTH}
      value={failure?.values.full_name ?? fullName}
      error={failure?.errors.full_name}
    />
    <Isian
      label="Nomor WhatsApp"
      name="whatsapp"
      type="tel"
      inputmode="tel"
      autocomplete="tel"
      required
      value={failure?.values.whatsapp ?? toLocalWhatsApp(whatsApp)}
      hint="Dipakai mitra untuk menghubungi Anda, misalnya 0812 3456 7890."
      error={failure?.errors.whatsapp}
    />
    {#if failure?.message && !hasFieldErrors && !isServerFailure(failure)}
      <p role="alert" class="text-kecil font-semibold text-cap-merah hp:col-span-2">
        {failure.message}
      </p>
    {/if}
    <div class="hp:col-span-2">
      <Tombol type="submit" isBusy={isSubmitting}>Simpan profil</Tombol>
    </div>
  </form>
</section>
