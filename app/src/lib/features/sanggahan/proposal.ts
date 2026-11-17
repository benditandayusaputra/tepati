import type { DisputeLine } from './types';

export type ProposalInputs = Record<string, string | number | null | undefined>;

export function changedProposal(
  lines: DisputeLine[],
  values: ProposalInputs,
): Record<string, number> {
  const proposal: Record<string, number> = {};
  for (const line of lines) {
    const text = String(values[line.key] ?? '').trim();
    if (text === '') continue;
    const value = Number(text);
    if (Number.isInteger(value) && value !== line.recorded) proposal[line.key] = value;
  }
  return proposal;
}

export function proposalRows(
  lines: DisputeLine[],
  proposal: Record<string, number>,
): { label: string; recorded: number; proposed: number }[] {
  return lines
    .filter((line) => proposal[line.key] !== undefined)
    .map((line) => ({
      label: line.label,
      recorded: line.recorded,
      proposed: proposal[line.key] ?? 0,
    }));
}
