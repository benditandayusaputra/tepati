import { formatDate } from '#lib/domain/dates.ts';
import type { Role } from '#lib/features/navigasi/roles.ts';
import { PROPOSAL_STATUS } from '#lib/features/titip/labels.ts';
import type { ProposalSummary } from '#lib/features/titip/types.ts';
import { toneOn } from '#lib/ui/cell-tone.ts';
import { choiceField, searchField, statusField } from './fields';
import { businessEmpty } from './kosong';
import { PROPOSAL_DIRECTION } from './labels';
import type { FilterField, LinkAction, ListView } from './types';

export const PROPOSAL_FILTERS = ['q', 'arah', 'status'] as const;

function proposalStatusText(proposal: ProposalSummary): string {
  const turn = proposal.is_my_turn ? ', giliran Anda' : '';
  return `${PROPOSAL_STATUS[proposal.status] ?? proposal.status}${turn}`;
}

export const PROPOSAL_VIEW: ListView<ProposalSummary> = {
  caption: 'Daftar Ajuan',
  noun: 'ajuan',
  columns: [
    { key: 'nomor', label: 'Nomor' },
    { key: 'mitra', label: 'Mitra' },
    { key: 'arah', label: 'Arah' },
    { key: 'status', label: 'Status' },
    { key: 'diperbarui', label: 'Diperbarui' },
  ],
  rowOf: (proposal) => ({
    key: proposal.id,
    href: `/app/ajuan/${proposal.id}`,
    cells: {
      nomor: proposal.number,
      mitra: proposal.other_name,
      arah: proposal.is_incoming ? 'Masuk' : 'Keluar',
      status: proposalStatusText(proposal),
      diperbarui: formatDate(proposal.updated_at),
    },
    sortValues: { diperbarui: proposal.updated_at },
    tones: toneOn('status', proposal.is_my_turn ? 'peringatan' : undefined),
  }),
};

export const PROPOSAL_FIELDS: FilterField[] = [
  searchField('Cari nomor atau mitra'),
  choiceField({
    name: 'arah',
    label: 'Arah',
    placeholder: 'Semua arah',
    labels: PROPOSAL_DIRECTION,
  }),
  statusField(PROPOSAL_STATUS),
];

const FIND_STORE: LinkAction = { label: 'Cari toko', href: '/cari/toko' };
const FIND_CONSIGNOR: LinkAction = { label: 'Cari penitip', href: '/cari/penitip' };

export const PROPOSAL_FIND: Partial<Record<Role, LinkAction>> = {
  penitip: FIND_STORE,
  toko: FIND_CONSIGNOR,
};

export const PROPOSAL_EMPTY = businessEmpty({
  penitip: {
    message: 'Belum ada ajuan.',
    illustration: 'IL-02',
    action: FIND_STORE,
  },
  toko: {
    message: 'Belum ada ajuan.',
    illustration: 'IL-02',
    action: { label: 'Lengkapi profil toko', href: '/app/usaha' },
  },
});
