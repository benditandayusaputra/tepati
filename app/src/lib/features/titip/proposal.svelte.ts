import { goto } from '$app/navigation';
import { requestApi } from '#lib/features/akun/client.ts';
import { ActionState } from './action.svelte';
import type { AgreementText, PricingModel, Product, Revision, Terms } from './types';

const DEFAULT_CUTOFF_MINUTES = 17 * 60;
const DEFAULT_FAILED_FEE = 10_000;
const BPS_PER_PERCENT = 100;

export interface ItemDraft {
  productID: string;
  productName: string;
  unit: string;
  isIncluded: boolean;
  model: PricingModel;
  retailPrice: number | null;
  depositPrice: number | null;
  commissionPercent: number | null;
}

export function defaultTerms(): Terms {
  return {
    settlement_schedule: 'ON_COUNT',
    settlement_cutoff_minute: null,
    payment_term_days: 0,
    count_rhythm: 'EACH_VISIT',
    standing_weekdays: [],
    standing_window: null,
    notice_cutoff_days: 1,
    notice_cutoff_minutes: DEFAULT_CUTOFF_MINUTES,
    failed_delivery_fee: DEFAULT_FAILED_FEE,
    note: '',
  };
}

export function itemsFromProducts(products: Product[]): ItemDraft[] {
  return products.map((product) => ({
    productID: product.id,
    productName: product.name,
    unit: product.unit,
    isIncluded: false,
    model: 'FIXED_DEPOSIT',
    retailPrice: product.suggested_retail_price,
    depositPrice: product.suggested_deposit_price,
    commissionPercent: null,
  }));
}

export function itemsFromRevision(revision: Revision): ItemDraft[] {
  return revision.items.map((item) => ({
    productID: item.product_id,
    productName: item.product_name,
    unit: item.unit,
    isIncluded: true,
    model: item.pricing_model,
    retailPrice: item.retail_price,
    depositPrice: item.deposit_price,
    commissionPercent: item.commission_bps === null ? null : item.commission_bps / BPS_PER_PERCENT,
  }));
}

function itemPayload(item: ItemDraft) {
  const isCommission = item.model === 'COMMISSION';
  return {
    product_id: item.productID,
    pricing_model: item.model,
    retail_price: item.retailPrice ?? 0,
    deposit_price: isCommission ? null : (item.depositPrice ?? 0),
    commission_bps: isCommission
      ? Math.round((item.commissionPercent ?? 0) * BPS_PER_PERCENT)
      : null,
  };
}

export class ProposalForm {
  terms = $state<Terms>(defaultTerms());
  items = $state<ItemDraft[]>([]);
  message = $state('');
  preview = $state<AgreementText | null>(null);
  previewError = $state('');
  action = new ActionState();

  constructor(seed: () => { terms?: Terms; items: ItemDraft[] }) {
    const initial = seed();
    this.items = initial.items;
    if (initial.terms) this.terms = initial.terms;
  }

  offer() {
    return {
      terms: this.terms,
      items: this.items.filter((item) => item.isIncluded).map(itemPayload),
      message: this.message,
    };
  }

  async showPreview(targetOrgID: string) {
    this.previewError = '';
    const result = await requestApi<AgreementText>('POST', '/proposals/preview', {
      target_org_id: targetOrgID,
      kind: 'NEW',
      offer: this.offer(),
    });
    if (result.ok) {
      this.preview = result.value;
      return;
    }
    this.preview = null;
    this.previewError = result.error.message;
  }

  submit(targetOrgID: string) {
    return this.action.run<{ id: string }>({
      method: 'POST',
      path: '/proposals',
      body: { target_org_id: targetOrgID, kind: 'NEW', offer: this.offer() },
      onDone: (created) => goto(`/app/ajuan/${created.id}`),
    });
  }

  counter(proposalID: string) {
    return this.action.run({
      method: 'POST',
      path: `/proposals/${proposalID}/counter`,
      body: this.offer(),
      success: 'Tawaran balik terkirim.',
    });
  }
}
