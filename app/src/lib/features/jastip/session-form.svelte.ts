import { isoToLocalInput, localToISO } from '#lib/domain/zones.ts';
import type { JastipSession } from './types';

const BPS_PER_PERCENT = 100;
const DEFAULT_UNIT_QUOTA = 100;
const DEFAULT_APPROVAL_MINUTES = 60;
const DEFAULT_COMPENSATION_BPS = 1000;
const SHIPPING_NONE = 'NONE';
const DEFAULT_SHIPPING = 'ACTUAL_CAPPED';

export class SessionForm {
  title = $state('');
  description = $state('');
  orderDeadline = $state('');
  shopStart = $state('');
  shopEnd = $state('');
  arriveFrom = $state('');
  arriveTo = $state('');
  handover = $state('EXPEDITION');
  shippingModel = $state(DEFAULT_SHIPPING);
  shippingEstimate = $state<number | null>(null);
  shippingCap = $state<number | null>(null);
  shippingFlat = $state<number | null>(null);
  feePercent = $state<number | null>(10);
  scheme = $state('DEPOSIT');
  depositPercent = $state<number | null>(50);
  orderQuota = $state<number | null>(15);
  unitQuota = DEFAULT_UNIT_QUOTA;

  fill(session: JastipSession) {
    this.title = session.title;
    this.description = session.description;
    this.orderDeadline = isoToLocalInput(session.order_deadline, session.timezone);
    this.shopStart = isoToLocalInput(session.shop_start, session.timezone);
    this.shopEnd = isoToLocalInput(session.shop_end, session.timezone);
    this.arriveFrom = session.arrive_from;
    this.arriveTo = session.arrive_to;
    this.handover = session.handover;
    this.fillMoney(session);
  }

  private fillMoney(session: JastipSession) {
    this.shippingModel =
      session.shipping_model === SHIPPING_NONE ? DEFAULT_SHIPPING : session.shipping_model;
    this.shippingEstimate = session.shipping_estimate || null;
    this.shippingCap = session.shipping_cap || null;
    this.shippingFlat = session.shipping_flat || null;
    this.feePercent = session.fee_bps / BPS_PER_PERCENT;
    this.scheme = session.schemes[0] ?? this.scheme;
    this.depositPercent = session.deposit_bps / BPS_PER_PERCENT || this.depositPercent;
    this.orderQuota = session.order_quota;
    this.unitQuota = session.unit_quota;
  }

  body(timezone: string) {
    return {
      title: this.title,
      description: this.description,
      order_deadline: localToISO(this.orderDeadline, timezone),
      shop_start: localToISO(this.shopStart, timezone),
      shop_end: localToISO(this.shopEnd, timezone),
      arrive_from: this.arriveFrom,
      arrive_to: this.arriveTo,
      handover: this.handover,
      shipping_model: this.handover === 'MEETUP' ? 'FREE' : this.shippingModel,
      shipping_flat: this.shippingFlat ?? 0,
      shipping_estimate: this.shippingEstimate ?? 0,
      shipping_cap: this.shippingCap ?? 0,
      fee_model: 'PERCENT',
      fee_bps: Math.round((this.feePercent ?? 0) * BPS_PER_PERCENT),
      fee_per_unit: 0,
      fee_minimum: 0,
      schemes: [this.scheme],
      deposit_bps: Math.round((this.depositPercent ?? 0) * BPS_PER_PERCENT),
      approval_minutes: DEFAULT_APPROVAL_MINUTES,
      compensation_bps: DEFAULT_COMPENSATION_BPS,
      order_quota: this.orderQuota ?? 0,
      unit_quota: this.unitQuota,
    };
  }
}
