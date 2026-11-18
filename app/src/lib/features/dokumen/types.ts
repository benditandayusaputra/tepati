export type DocumentStatus = 'OFFERED' | 'EFFECTIVE' | 'VOID' | 'ENDED' | 'EXPIRED';

export interface DocumentSummary {
  id: string;
  number: string;
  kind: string;
  kind_label: string;
  status: DocumentStatus;
  created_at: string;
  effective_at: string | null;
  other_name: string;
}

export interface Party {
  role: string;
  org_name: string;
  address: string;
  owner_name: string;
}

export interface Signature {
  part: 'OFFER' | 'ACCEPTANCE';
  signer_name: string;
  signer_title: string;
  org_name: string;
  statement: string;
  signed_at: string;
  signed_label: string;
  method: 'PASSWORD_STEP_UP' | 'PASSKEY_STEP_UP';
}

export interface DocumentDetail extends DocumentSummary {
  offer: {
    title: string;
    display_zone: string;
    summary: string[];
    sections: { heading: string; paragraphs: string[] }[];
    offerer: Party;
    acceptor: Party | null;
  };
  offer_canonical: string;
  acceptance_canonical: string | null;
  offer_hash: string;
  acceptance_hash: string;
  document_hash: string;
  pdf_sha256: string;
  verify_code: string;
  has_pdf: boolean;
  can_accept: boolean;
  accept_statement: string;
  seal_intact: boolean;
  signatures: Signature[];
}

export interface DocumentCheck {
  kind_label: string;
  number: string;
  status: DocumentStatus;
  party_names: string[];
  signatures: { label: string; org_name: string; signed_at: string }[];
  document_hash: string;
  pdf_sha256: string;
  effective_at: string | null;
}

export const STATUS_LABELS: Record<DocumentStatus, string> = {
  OFFERED: 'Menunggu tanda tangan',
  EFFECTIVE: 'Berlaku',
  VOID: 'Batal',
  ENDED: 'Berakhir',
  EXPIRED: 'Kedaluwarsa',
};

export const METHOD_LABELS: Record<Signature['method'], string> = {
  PASSWORD_STEP_UP: 'kata sandi',
  PASSKEY_STEP_UP: 'passkey',
};

export const PART_LABELS: Record<Signature['part'], string> = {
  OFFER: 'Penawaran',
  ACCEPTANCE: 'Penerimaan',
};
