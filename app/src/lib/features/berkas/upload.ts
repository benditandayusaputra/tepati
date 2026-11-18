import type { ApiError, Result } from '#lib/features/akun/client.ts';

export type FilePurpose =
  'ORG_LOGO' | 'ORG_PHOTO' | 'QRIS' | 'EVIDENCE' | 'PRODUCT_PHOTO' | 'PAYMENT_PROOF' | 'AVATAR';
export type FileSource = 'CAMERA' | 'GALLERY';

interface UploadedFile {
  id: string;
}

interface UploadEnvelope {
  code: string;
  message: string;
  data?: UploadedFile;
}

const NETWORK_ERROR: ApiError = {
  code: 'SERVICE_UNAVAILABLE',
  message: 'Layanan sedang sibuk. Coba lagi sebentar lagi.',
  fields: {},
};

export async function uploadImage(
  image: Blob,
  purpose: FilePurpose,
  source: FileSource,
): Promise<Result<UploadedFile>> {
  const form = new FormData();
  form.set('purpose', purpose);
  form.set('source', source);
  form.set('file', image, 'foto.jpg');
  const envelope = await post(form);
  if (!envelope) return { ok: false, error: NETWORK_ERROR };
  if (!envelope.data) {
    return { ok: false, error: { code: envelope.code, message: envelope.message, fields: {} } };
  }
  return { ok: true, value: envelope.data };
}

async function post(form: FormData): Promise<UploadEnvelope | null> {
  try {
    const response = await fetch('/api/files', { method: 'POST', body: form });
    return (await response.json()) as UploadEnvelope;
  } catch {
    return null;
  }
}
