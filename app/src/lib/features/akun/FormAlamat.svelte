<script lang="ts">
  import { isServerFailure, retryToast } from '#lib/domain/feedback.ts';
  import type { ActionState } from '#lib/features/titip/action.svelte.ts';
  import type { Region } from '#lib/features/usaha/types.ts';
  import PilihKota from '#lib/features/wilayah/PilihKota.svelte';
  import { focusFirstInvalid } from '#lib/ui/focus.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';

  interface Props {
    formID: string;
    provinces: Region[];
    action: ActionState;
    onSaved: () => void;
  }

  const MAX_LABEL_LENGTH = 30;
  const MAX_ADDRESS_LENGTH = 200;
  const POSTAL_CODE_LENGTH = 5;
  let { formID, provinces, action, onSaved }: Props = $props();
  const toasts = useToasts();
  const emptyDraft = () => ({
    label: '',
    recipient: '',
    phone: '',
    address: '',
    city_code: '',
    postal_code: '',
  });
  let draft = $state(emptyDraft());
  let formElement: HTMLFormElement | undefined = $state();
  let hasFieldErrors = $derived(Object.keys(action.fields).length > 0);

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    const isSaved = await action.run({
      method: 'POST',
      path: '/auth/me/addresses',
      body: draft,
      onDone: () => {
        toasts.show({ tone: 'berhasil', message: 'Alamat disimpan.' });
        draft = emptyDraft();
        onSaved();
      },
    });
    if (isSaved || !formElement) return;
    const form = formElement;
    if (isServerFailure(action)) toasts.show(retryToast(action.error, () => form.requestSubmit()));
    else await focusFirstInvalid(form);
  }
</script>

<form
  id={formID}
  bind:this={formElement}
  class="mt-4 grid grid-cols-[minmax(0,1fr)] gap-4 hp:grid-cols-2"
  onsubmit={submit}
>
  <Isian
    label="Nama alamat"
    name="label"
    required
    maxlength={MAX_LABEL_LENGTH}
    hint="Misalnya Rumah atau Kantor."
    bind:value={draft.label}
    error={action.fields.label}
  />
  <Isian
    label="Nama penerima"
    name="recipient"
    autocomplete="name"
    required
    bind:value={draft.recipient}
    error={action.fields.recipient}
  />
  <Isian
    label="Nomor HP penerima"
    name="phone"
    type="tel"
    inputmode="tel"
    autocomplete="tel"
    required
    bind:value={draft.phone}
    error={action.fields.phone}
  />
  <Isian
    label="Kode pos (boleh kosong)"
    name="postal_code"
    inputmode="numeric"
    autocomplete="postal-code"
    maxlength={POSTAL_CODE_LENGTH}
    bind:value={draft.postal_code}
    error={action.fields.postal_code}
  />
  <div class="hp:col-span-2">
    <Isian
      label="Alamat lengkap"
      name="address"
      autocomplete="street-address"
      required
      maxlength={MAX_ADDRESS_LENGTH}
      hint="Jalan, nomor rumah, RT dan RW, serta patokan."
      bind:value={draft.address}
      error={action.fields.address}
    />
  </div>
  <div class="hp:col-span-2">
    <PilihKota {provinces} bind:cityCode={draft.city_code} errors={action.fields} />
  </div>
  {#if action.error && !hasFieldErrors && !isServerFailure(action)}
    <p role="alert" class="text-kecil font-semibold text-cap-merah hp:col-span-2">{action.error}</p>
  {/if}
</form>
