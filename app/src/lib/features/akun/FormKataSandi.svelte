<script lang="ts">
  import { enhance } from '$app/forms';
  import { isServerFailure } from '#lib/domain/feedback.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { DEMO_CREDENTIALS_NOTE } from './demo';
  import { submitWithFeedback } from './submit';

  interface Failure {
    message: string;
    errors: Record<string, string>;
    status?: number;
  }

  interface Props {
    isDemo: boolean;
    failure?: Failure | null;
  }

  const MIN_PASSWORD_LENGTH = 10;
  let { isDemo, failure = null }: Props = $props();
  const id = $props.id();
  const toasts = useToasts();
  let isSubmitting = $state(false);
  let hasFieldErrors = $derived(Object.keys(failure?.errors ?? {}).length > 0);
</script>

<section aria-labelledby={id} class="flex min-w-0 flex-col gap-4 rounded-kartu bg-lembar p-5">
  <h2 {id} class="text-judul-kartu font-bold">Kata sandi</h2>
  <p class="text-kecil text-tinta-redup">
    Setelah diganti, semua perangkat lain keluar dari akun. Perangkat ini tetap masuk.
  </p>
  {#if isDemo}
    <p class="text-kecil font-semibold">{DEMO_CREDENTIALS_NOTE}</p>
  {:else}
    <form
      method="POST"
      action="?/password"
      use:enhance={submitWithFeedback({
        toasts,
        success: 'Kata sandi diganti. Semua perangkat lain sudah keluar dari akun.',
        reset: true,
        onBusy: (value) => (isSubmitting = value),
      })}
      class="flex flex-col gap-4"
    >
      <Isian
        label="Kata sandi saat ini"
        name="current_password"
        type="password"
        autocomplete="current-password"
        required
        error={failure?.errors.current_password}
      />
      <Isian
        label="Kata sandi baru"
        name="password"
        type="password"
        autocomplete="new-password"
        required
        minlength={MIN_PASSWORD_LENGTH}
        hint="Paling sedikit 10 karakter. Hindari kata sandi yang umum."
        error={failure?.errors.password}
      />
      <Isian
        label="Ulangi kata sandi baru"
        name="password_repeat"
        type="password"
        autocomplete="new-password"
        required
        error={failure?.errors.password_repeat}
      />
      {#if failure?.message && !hasFieldErrors && !isServerFailure(failure)}
        <p role="alert" class="text-kecil font-semibold text-cap-merah">{failure.message}</p>
      {/if}
      <Tombol type="submit" class="self-start" isBusy={isSubmitting}>Ganti kata sandi</Tombol>
    </form>
  {/if}
</section>
