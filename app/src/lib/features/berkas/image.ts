const MAX_WIDTH = 1280;
const JPEG_QUALITY = 0.85;
const STAMP_FONT_PX = 22;
const STAMP_PADDING_PX = 10;
const STAMP_BASELINE = 0.8;

export async function prepareImage(file: Blob, stamp?: string): Promise<Blob> {
  const bitmap = await createImageBitmap(file);
  const scale = Math.min(1, MAX_WIDTH / bitmap.width);
  const canvas = document.createElement('canvas');
  canvas.width = Math.round(bitmap.width * scale);
  canvas.height = Math.round(bitmap.height * scale);
  const context = canvas.getContext('2d');
  if (!context) throw new Error('canvas tidak tersedia');
  context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  if (stamp) drawStamp(context, canvas.height, stamp);
  return toJpeg(canvas);
}

function drawStamp(context: CanvasRenderingContext2D, canvasHeight: number, stamp: string) {
  context.font = `600 ${STAMP_FONT_PX}px "IBM Plex Mono", monospace`;
  const width = context.measureText(stamp).width + STAMP_PADDING_PX * 2;
  const height = STAMP_FONT_PX + STAMP_PADDING_PX * 2;
  const top = canvasHeight - height;
  context.fillStyle = 'rgba(0, 0, 0, 0.6)';
  context.fillRect(0, top, width, height);
  context.fillStyle = '#ffffff';
  context.fillText(
    stamp,
    STAMP_PADDING_PX,
    top + STAMP_PADDING_PX + STAMP_FONT_PX * STAMP_BASELINE,
  );
}

function toJpeg(canvas: HTMLCanvasElement): Promise<Blob> {
  return new Promise((resolve, reject) => {
    canvas.toBlob(
      (blob) => (blob ? resolve(blob) : reject(new Error('gagal mengodekan gambar'))),
      'image/jpeg',
      JPEG_QUALITY,
    );
  });
}
