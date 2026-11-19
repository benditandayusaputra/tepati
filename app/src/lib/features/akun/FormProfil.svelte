<script lang="ts">
  import { isServerFailure } from '#lib/domain/feedback.ts';
  import { toLocalWhatsApp } from '#lib/domain/phone.ts';
  import { ImageDraft } from '#lib/features/berkas/draft.svelte.ts';
  import PilihGambar from '#lib/features/berkas/PilihGambar.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import KartuEdit from './KartuEdit.svelte';

  interface Failure {
    message: string;
    errors: Record<string, string>;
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
  const avatar = new ImageDraft('AVATAR');
  let hasFieldErrors = $derived(Object.keys(failure?.errors ?? {}).length > 0);
  let message = $derived(
    !failure || hasFieldErrors || isServerFailure(failure) ? undefined : failure.message,
  );
</script>

<KartuEdit
  title="Profil"
  caption="Foto, nama, dan nomor WhatsApp yang dilihat mitra."
  icon="akun"
  action="?/profile"
  success="Profil disimpan."
  {message}
  prepare={(formData) => avatar.attach(formData, 'avatar_file_id')}
  onReset={() => avatar.reset()}
>
  {#snippet children(isEditing)}
    <PilihGambar
      draft={avatar}
      storedID={avatarFileID}
      {isEditing}
      label="Foto profil"
      alt="Foto profil {fullName}"
      icon="akun"
      isRound
      canRemove
    />
    <div class="grid grid-cols-[minmax(0,1fr)] gap-4 hp:grid-cols-2">
      <Isian
        label="Nama lengkap"
        name="full_name"
        autocomplete="name"
        required
        maxlength={MAX_NAME_LENGTH}
        value={fullName}
        error={isEditing ? failure?.errors.full_name : undefined}
      />
      <Isian
        label="Nomor WhatsApp"
        name="whatsapp"
        type="tel"
        inputmode="tel"
        autocomplete="tel"
        required
        value={toLocalWhatsApp(whatsApp)}
        hint="Dipakai mitra untuk menghubungi Anda, misalnya 0812 3456 7890."
        error={isEditing ? failure?.errors.whatsapp : undefined}
      />
    </div>
  {/snippet}
</KartuEdit>
