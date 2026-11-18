<script lang="ts">
  import { isServerFailure, retryToast } from '#lib/domain/feedback.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import { focusFirstInvalid } from '#lib/ui/focus.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { DEMO_CREDENTIALS_NOTE } from './demo';
  import KonfirmasiIdentitas from './KonfirmasiIdentitas.svelte';

  interface Props {
    email: string;
    isVerified: boolean;
    isDemo: boolean;
  }

  let { email, isVerified, isDemo }: Props = $props();
  const id = $props.id();
  const formID = `${id}-ganti-email`;
  const action = new ActionState();
  const toasts = useToasts();
  let isOpen = $state(false);
  let newEmail = $state('');
  let formElement: HTMLFormElement | undefined = $state();

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    const isSent = await action.run<{ new_email: string }>({
      method: 'POST',
      path: '/auth/email-change',
      body: { new_email: newEmail },
      onDone: (value) => {
        isOpen = false;
        newEmail = '';
        toasts.show({
          tone: 'berhasil',
          message: `Tautan dikirim ke ${value.new_email}. Buka email itu untuk menyelesaikan penggantian.`,
        });
      },
    });
    if (isSent || action.needsStepUp || !formElement) return;
    const form = formElement;
    if (isServerFailure(action)) toasts.show(retryToast(action.error, () => form.requestSubmit()));
    else await focusFirstInvalid(form);
  }
</script>

<section aria-labelledby={id} class="flex min-w-0 flex-col gap-3 rounded-kartu bg-lembar p-5">
  <h2 {id} class="text-judul-kartu font-bold">Email</h2>
  <p class="font-semibold break-all">{email}</p>
  <p class="text-kecil font-semibold {isVerified ? 'text-cap-hijau' : 'text-cap-kuning'}">
    {isVerified ? 'Sudah terverifikasi.' : 'Belum terverifikasi.'}
  </p>
  {#if isDemo}
    <p class="text-kecil text-tinta-redup">{DEMO_CREDENTIALS_NOTE}</p>
  {:else}
    <Tombol variant="garis" class="self-start" onclick={() => (isOpen = true)}>Ganti email</Tombol>
  {/if}
</section>

<Dialog title="Ganti email" bind:isOpen>
  <p class="mt-2 text-kecil text-tinta-redup">
    Kami mengirim tautan ke email baru. Email akun berganti setelah tautan itu dibuka, dan email
    lama menerima pemberitahuan.
  </p>
  <form id={formID} bind:this={formElement} class="mt-4 flex flex-col gap-3" onsubmit={submit}>
    <Isian
      label="Email baru"
      name="new_email"
      type="email"
      autocomplete="email"
      required
      bind:value={newEmail}
      error={action.fields.new_email}
    />
    {#if action.error && !action.fields.new_email && !isServerFailure(action)}
      <p role="alert" class="text-kecil font-semibold text-cap-merah">{action.error}</p>
    {/if}
  </form>
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isOpen = false)}>Batal</Tombol>
    <Tombol type="submit" form={formID} isBusy={action.isBusy}>Kirim tautan</Tombol>
  {/snippet}
</Dialog>

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
