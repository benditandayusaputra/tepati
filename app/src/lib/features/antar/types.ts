export type PlanSide = 'STORE' | 'CONSIGNOR';

export interface DeliveryPlan {
  id: string;
  number: string;
  partnership_id: string;
  my_side: PlanSide;
  store_name: string;
  consignor_name: string;
  store_timezone: string;
  source: 'REQUEST' | 'STANDING';
  status: string;
  window_start: string;
  window_end: string;
  proposed_start: string | null;
  proposed_end: string | null;
  expected_items: string;
  note: string;
  answer_by: string | null;
  decline_reason: string;
  cancel_reason: string;
  is_short_notice: boolean;
  is_late: boolean;
  drop_id: string | null;
  can_confirm: boolean;
  can_accept: boolean;
  can_cancel: boolean;
  can_no_show: boolean;
  can_fail: boolean;
}

export interface FailedDelivery {
  id: string;
  plan_id: string | null;
  partnership_id: string;
  reason: string;
  photo_file_id: string;
  distance_bucket: string;
  status: string;
  fee_amount: number;
  recorded_at: string;
  store_name: string;
  consignor_name: string;
  store_timezone: string;
  my_side: PlanSide;
  can_object: boolean;
}
