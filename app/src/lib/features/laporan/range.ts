export type RangeKey = 'hari-ini' | '7-hari' | '30-hari' | 'bulan-ini' | 'bulan-lalu' | 'atur';
export type PresetKey = Exclude<RangeKey, 'atur'>;

export interface RangeChoice {
  key: RangeKey;
  from: string;
  to: string;
}

export const RANGE_PRESETS: Record<PresetKey, string> = {
  'hari-ini': 'TODAY',
  '7-hari': 'LAST_7',
  '30-hari': 'LAST_30',
  'bulan-ini': 'THIS_MONTH',
  'bulan-lalu': 'LAST_MONTH',
};

export const RANGE_ORDER: RangeKey[] = [
  'hari-ini',
  '7-hari',
  '30-hari',
  'bulan-ini',
  'bulan-lalu',
  'atur',
];

export const RANGE_LABELS: Record<RangeKey, string> = {
  'hari-ini': 'Hari ini',
  '7-hari': '7 hari',
  '30-hari': '30 hari',
  'bulan-ini': 'Bulan ini',
  'bulan-lalu': 'Bulan lalu',
  atur: 'Atur sendiri',
};

export const CUSTOM_RANGE = 'atur' satisfies RangeKey;
const DEFAULT_RANGE: PresetKey = '30-hari';
const TODAY_PRESET = 'TODAY';

export interface QuerySource {
  searchParams: { get(name: string): string | null };
}

function isRangeKey(value: string): value is RangeKey {
  return RANGE_ORDER.some((key) => key === value);
}

function param(url: QuerySource, name: string): string {
  return url.searchParams.get(name)?.trim() ?? '';
}

function queryOf(values: Record<string, string>): string {
  return new URLSearchParams(values).toString();
}

export function rangeChoiceOf(url: QuerySource): RangeChoice {
  const key = param(url, 'rentang');
  return {
    key: isRangeKey(key) ? key : DEFAULT_RANGE,
    from: param(url, 'dari'),
    to: param(url, 'sampai'),
  };
}

export function apiRangeQuery(choice: RangeChoice): string {
  if (choice.key !== CUSTOM_RANGE) return queryOf({ preset: RANGE_PRESETS[choice.key] });
  const hasDates = choice.from !== '' || choice.to !== '';
  return hasDates
    ? queryOf({ from: choice.from, to: choice.to })
    : queryOf({ preset: RANGE_PRESETS[DEFAULT_RANGE] });
}

export function dayQuery(url: QuerySource): string {
  const day = param(url, 'tanggal');
  return day === '' ? queryOf({ preset: TODAY_PRESET }) : queryOf({ from: day, to: day });
}

export function keptParams(url: QuerySource, names: string[]): [string, string][] {
  return names.flatMap((name): [string, string][] => {
    const value = param(url, name);
    return value === '' ? [] : [[name, value]];
  });
}

export function rangeHref(url: QuerySource, key: RangeKey, tab: string): string {
  const query = new URLSearchParams([
    ['rentang', key],
    ['tab', tab],
    ...keptParams(url, ['tanggal']),
  ]);
  return `?${query.toString()}`;
}
