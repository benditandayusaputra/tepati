<script lang="ts">
  import { enhance } from '$app/forms';
  import type { Snippet } from 'svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { EditState } from './edit.svelte';
  import { submitWithFeedback } from './submit';

  interface Props {
    title: string;
    caption?: string;
    icon: IconName;
    action: string;
    success: string;
    message?: string;
    prepare?: (formData: FormData) => Promise<string>;
    onReset?: () => void;
    children: Snippet<[boolean]>;
  }

  let { title, caption, icon, action, success, message, prepare, onReset, children }: Props =
    $props();
  const id = $props.id();
  const toasts = useToasts();
  const edit = new EditState();

  function close() {
    edit.close();
    onReset?.();
  }
</script>

<section
  aria-labelledby="{id}-judul"
  class="flex min-w-0 flex-col overflow-hidden rounded-kartu bg-lembar shadow-md shadow-tinta/10"
>
  <header
    class="flex flex-wrap items-center justify-between gap-3 border-b border-garis-tipis bg-karbon-lembut/60 px-5 py-4"
  >
    <div class="flex min-w-0 items-center gap-3">
      <span
        class="grid size-10 flex-none place-items-center rounded-ikon bg-lembar text-karbon shadow-md shadow-tinta/10"
      >
        <Ikon name={icon} size={21} />
      </span>
      <div class="min-w-0">
        <h2 id="{id}-judul" class="text-judul-kartu font-bold">{title}</h2>
        {#if caption}
          <p class="text-[13px] leading-[18px] text-tinta-redup">{caption}</p>
        {/if}
      </div>
    </div>
    <div class="flex flex-wrap gap-2">
      {#if edit.isEditing}
        <Tombol
          variant="garis"
          aria-label="Batal edit {title.toLowerCase()}"
          disabled={edit.isSaving}
          onclick={close}
        >
          Batal
        </Tombol>
        <Tombol
          type="submit"
          form="{id}-form"
          aria-label="Simpan {title.toLowerCase()}"
          isBusy={edit.isSaving}
        >
          Simpan
        </Tombol>
      {:else}
        <Tombol
          variant="garis"
          aria-label="Edit {title.toLowerCase()}"
          onclick={() => edit.start()}
        >
          <Ikon name="catat" size={18} />Edit
        </Tombol>
      {/if}
    </div>
  </header>
  <form
    id="{id}-form"
    method="POST"
    {action}
    use:enhance={submitWithFeedback({
      toasts,
      success,
      reset: false,
      prepare,
      onBusy: (value) => (edit.isSaving = value),
      onSaved: close,
    })}
    class="p-5"
  >
    {#key edit.version}
      <fieldset disabled={!edit.isEditing || edit.isSaving} class="flex min-w-0 flex-col gap-4">
        <legend class="sr-only">{title}</legend>
        {@render children(edit.isEditing)}
      </fieldset>
    {/key}
    {#if edit.isEditing && message}
      <p role="alert" class="mt-4 text-kecil font-semibold text-cap-merah">{message}</p>
    {/if}
  </form>
</section>
