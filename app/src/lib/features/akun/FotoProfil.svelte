<script lang="ts">
  import { isServerFailure, retryToast } from '#lib/domain/feedback.ts';
  import AmbilFoto from '#lib/features/berkas/AmbilFoto.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';

  interface Props {
    avatarFileID: string | null;
    fullName: string;
  }

  const AVATAR_SIZE = 80;
  const AVATAR_ICON_SIZE = 32;
  let { avatarFileID, fullName }: Props = $props();
  const action = new ActionState();
  const toasts = useToasts();
  const confirmation = useConfirmation();
  const REMOVE_PROMPT = {
    title: 'Hapus foto profil?',
    message: 'Foto profil diganti dengan ikon akun sampai Anda memasang foto baru.',
    confirmLabel: 'Hapus foto',
  };

  async function save(id: string | null) {
    const isSaved = await action.run({
      method: 'PUT',
      path: '/auth/me/avatar',
      body: { file_id: id },
      onDone: () => {
        toasts.show({
          tone: 'berhasil',
          message: id ? 'Foto profil diganti.' : 'Foto profil dihapus.',
        });
      },
    });
    if (!isSaved && isServerFailure(action))
      toasts.show(retryToast(action.error, () => void save(id)));
  }
</script>

<div class="flex flex-wrap items-center gap-4">
  {#if avatarFileID}
    <img
      src="/api/files/{avatarFileID}"
      alt="Foto profil {fullName}"
      width={AVATAR_SIZE}
      height={AVATAR_SIZE}
      class="size-20 rounded-full object-cover"
    />
  {:else}
    <span
      aria-hidden="true"
      class="flex size-20 items-center justify-center rounded-full bg-karbon-lembut text-karbon"
    >
      <Ikon name="akun" size={AVATAR_ICON_SIZE} />
    </span>
  {/if}
  <div class="flex flex-wrap items-start gap-2">
    <AmbilFoto
      label={avatarFileID ? 'Ganti foto' : 'Pasang foto'}
      purpose="AVATAR"
      onUploaded={(id) => void save(id)}
    />
    {#if avatarFileID}
      <Tombol
        variant="garis"
        isBusy={action.isBusy}
        onclick={() => void confirmation.runAfterConfirm(REMOVE_PROMPT, () => save(null))}
      >
        Hapus foto
      </Tombol>
    {/if}
  </div>
  <p class="w-full text-[13px] leading-[18px] text-tinta-redup">
    JPG atau PNG. Foto dikecilkan otomatis sebelum diunggah.
  </p>
  {#if action.error && !isServerFailure(action)}
    <p role="alert" class="w-full text-kecil font-semibold text-cap-merah">{action.error}</p>
  {/if}
</div>
