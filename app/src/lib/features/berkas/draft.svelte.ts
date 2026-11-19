import { prepareImage } from './image';
import { uploadImage, type FilePurpose } from './upload';

export interface PickedImage {
  file: Blob;
  preview: string;
}

export const MAX_ORG_PHOTOS = 5;

export function storedImageURL(fileID: string): string {
  return `/api/files/${fileID}`;
}

function pick(file: Blob): PickedImage {
  return { file, preview: URL.createObjectURL(file) };
}

function release(images: PickedImage[]): void {
  for (const image of images) URL.revokeObjectURL(image.preview);
}

async function upload(file: Blob, purpose: FilePurpose) {
  return uploadImage(await prepareImage(file), purpose, 'GALLERY');
}

export class ImageDraft {
  picked = $state<PickedImage | null>(null);
  isRemoved = $state(false);

  constructor(private readonly purpose: FilePurpose) {}

  choose(file: Blob): void {
    this.reset();
    this.picked = pick(file);
  }

  remove(): void {
    this.reset();
    this.isRemoved = true;
  }

  reset(): void {
    release(this.picked ? [this.picked] : []);
    this.picked = null;
    this.isRemoved = false;
  }

  sourceFor(storedID: string | null): string | null {
    if (this.picked) return this.picked.preview;
    if (this.isRemoved || !storedID) return null;
    return storedImageURL(storedID);
  }

  async attach(formData: FormData, field: string): Promise<string> {
    if (this.isRemoved) formData.set(`remove_${field}`, 'true');
    if (!this.picked) return '';
    const result = await upload(this.picked.file, this.purpose);
    if (!result.ok) return result.error.message;
    formData.set(field, result.value.id);
    return '';
  }
}

export class PhotoDraft {
  added = $state<PickedImage[]>([]);
  removed = $state<string[]>([]);

  constructor(private readonly purpose: FilePurpose) {}

  kept(stored: string[]): string[] {
    return stored.filter((id) => !this.removed.includes(id));
  }

  remaining(stored: string[]): number {
    return Math.max(0, MAX_ORG_PHOTOS - this.kept(stored).length - this.added.length);
  }

  add(files: Blob[], stored: string[]): void {
    const accepted = files.slice(0, this.remaining(stored)).map(pick);
    this.added = [...this.added, ...accepted];
  }

  drop(preview: string): void {
    release(this.added.filter((image) => image.preview === preview));
    this.added = this.added.filter((image) => image.preview !== preview);
  }

  remove(fileID: string): void {
    this.removed = [...this.removed, fileID];
  }

  reset(): void {
    release(this.added);
    this.added = [];
    this.removed = [];
  }

  async attach(formData: FormData, field: string): Promise<string> {
    for (const id of this.removed) formData.append(`removed_${field}`, id);
    for (const image of this.added) {
      const result = await upload(image.file, this.purpose);
      if (!result.ok) return result.error.message;
      formData.append(`added_${field}`, result.value.id);
    }
    return '';
  }
}
