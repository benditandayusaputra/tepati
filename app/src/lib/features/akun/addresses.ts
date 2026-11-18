export interface DeliveryAddress {
  id: string;
  label: string;
  recipient: string;
  phone: string;
  address: string;
  city_code: string;
  city_name: string;
  postal_code: string;
}

export const MAX_DELIVERY_ADDRESSES = 5;
