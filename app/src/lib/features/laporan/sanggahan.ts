import type { DonutSlice } from '#lib/domain/grafik.ts';
import { durationLabel, type ReportKpi, type ReportSheet } from '#lib/domain/laporan.ts';
import { formatThousands } from '#lib/domain/rupiah.ts';
import { DISPUTE_STATUS } from '#lib/features/sanggahan/labels.ts';
import { block, column, kpi, subtitleOf, totalRow } from './blok';
import type { DisputeReport } from './types';

const STATUS_ORDER = Object.keys(DISPUTE_STATUS);
const RESOLVED_LABEL = 'Selesai';
const RUNNING_LABEL = 'Masih berjalan';

function rankOf(status: string): number {
  const rank = STATUS_ORDER.indexOf(status);
  return rank < 0 ? STATUS_ORDER.length : rank;
}

function disputeKpis(report: DisputeReport): ReportKpi[] {
  const running = kpi(RUNNING_LABEL, report.running, 'count');
  running.tone = report.running > 0 ? 'peringatan' : 'umum';
  return [
    kpi('Dibuka', report.opened, 'count'),
    kpi(RESOLVED_LABEL, report.resolved, 'count'),
    running,
    kpi('Rata-rata waktu selesai', report.average_resolution_hours, 'hours'),
  ];
}

function disputeLead(report: DisputeReport): string {
  if (report.opened === 0) return 'Belum ada sanggahan pada rentang ini.';
  const lead = `${report.opened} sanggahan dibuka, ${report.resolved} selesai.`;
  const hours = report.average_resolution_hours;
  return hours === null ? lead : `${lead} Rata-rata selesai dalam ${durationLabel(hours)}.`;
}

export function disputeSheet(report: DisputeReport, businessName: string): ReportSheet {
  const outcomes = report.outcomes.toSorted((a, b) => rankOf(a.status) - rankOf(b.status));
  return {
    name: 'Sanggahan',
    title: 'Laporan sanggahan',
    subtitle: subtitleOf(businessName, report),
    lead: disputeLead(report),
    kpis: disputeKpis(report),
    blocks: [
      block({
        key: 'hasil',
        title: 'Hasil sanggahan',
        span: 'half',
        columns: [column('name', 'Hasil', 'text'), column('count', 'Sanggahan', 'count')],
        rows: outcomes.map((outcome) => ({
          key: outcome.status,
          values: { name: DISPUTE_STATUS[outcome.status] ?? outcome.status, count: outcome.count },
        })),
        total: totalRow({ count: report.opened }),
      }),
    ],
  };
}

export function progressSlices(report: DisputeReport): DonutSlice[] {
  return [
    {
      key: 'selesai',
      label: RESOLVED_LABEL,
      value: report.resolved,
      valueLabel: formatThousands(report.resolved),
      tone: 'hijau',
    },
    {
      key: 'berjalan',
      label: RUNNING_LABEL,
      value: report.running,
      valueLabel: formatThousands(report.running),
      tone: 'kuning',
    },
  ];
}
