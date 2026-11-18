type Step = (current: number, count: number) => number;

const STEPS = new Map<string, Step>([
  ['ArrowRight', (current, count) => (current + 1) % count],
  ['ArrowLeft', (current, count) => (current - 1 + count) % count],
  ['Home', () => 0],
  ['End', (_, count) => count - 1],
]);

export function rovingIndex(current: number, key: string, count: number): number | null {
  const step = STEPS.get(key);
  return step ? step(current, count) : null;
}
