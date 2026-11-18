export type DisputeSide = 'STORE' | 'CONSIGNOR';

export interface DisputeSummary {
  id: string;
  number: string;
  status: string;
  subject_type: string;
  subject_number: string;
  reason: string;
  partner_name: string;
  my_side: DisputeSide;
  turn_side: DisputeSide | '';
  respond_by: string | null;
  created_at: string;
  store_timezone: string;
}

export interface DisputeLine {
  key: string;
  label: string;
  recorded: number;
}

export interface DisputeRound {
  seq: number;
  side: DisputeSide | '';
  action: string;
  proposal: Record<string, number>;
  note: string;
  evidence_file_ids: string[];
  at: string;
}

export interface DisputeDetail extends DisputeSummary {
  store_name: string;
  consignor_name: string;
  claimant_side: DisputeSide;
  note: string;
  proposal: Record<string, number>;
  proposed_by_side: DisputeSide;
  is_bounded: boolean;
  escalated_at: string | null;
  escalation_ends_at: string | null;
  resolved_at: string | null;
  seal_code: string;
  subject: { type: string; number: string; link: string; measure: string; lines: DisputeLine[] };
  rounds: DisputeRound[];
  allowed: { accept: boolean; propose: boolean; maintain: boolean; withdraw: boolean };
  correction: {
    number: string;
    content: Record<string, unknown>;
    seal_code: string;
    at: string;
  } | null;
}
