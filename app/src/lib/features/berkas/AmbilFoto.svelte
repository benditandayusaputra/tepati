<script lang="ts">
  import { prepareImage } from './image';
  import { uploadImage, type FilePurpose, type FileSource } from './upload';

  interface Props {
    label: string;
    purpose: FilePurpose;
    source?: FileSource;
    stamp?: () => string;
    onUploaded: (fileID: string) => void;
    onOffline?: (image: Blob) => void;
  }

  const NETWORK_CODE = 'SERVICE_UNAVAILABLE';
  let { label, purpose, source = 'GALLERY', stamp, onUploaded, onOffline }: Props = $props();
  let error = $state('');
  let isBusy = $state(false);
  const id = $props.id();

  async function handleChange(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    isBusy = true;
    error = '';
    const image = await prepareImage(file, stamp?.());
    const result = await uploadImage(image, purpose, source);
    isBusy = false;
    input.value = '';
    if (!result.ok && result.error.code === NETWORK_CODE && onOffline) {
      onOffline(image);
      return;
    }
    if (!result.ok) {
      error = result.error.message;
      return;
    }
    onUploaded(result.value.id);
  }
</script>

<div class="flex flex-col gap-1.5">
  <label
    for={id}
    class="inline-flex min-h-11 cursor-pointer items-center justify-center rounded-kontrol border-[1.5px] border-garis-isian bg-lembar px-5 py-3 text-center text-[15px] leading-5 font-bold hover:border-tinta"
  >
    {isBusy ? 'Mengunggah...' : label}
  </label>
  <input
    {id}
    type="file"
    accept="image/jpeg,image/png,image/webp"
    capture={source === 'CAMERA' ? 'environment' : undefined}
    class="sr-only"
    disabled={isBusy}
    onchange={handleChange}
  />
  {#if error}
    <p role="alert" class="text-[13px] font-semibold text-cap-merah">{error}</p>
  {/if}
</div>
