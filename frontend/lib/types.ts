export interface User {
  id: string;
  name: string;
  email: string;
  role: 'owner' | 'cashier' | 'groomer';
  is_active: boolean;
  created_at: string;
}

export interface Customer {
  id: string;
  name: string;
  phone: string;
  email: string;
  address: string;
  notif_consent: boolean;
  pet_count: number;
  created_at: string;
}

export interface Pet {
  id: string;
  customer_id: string;
  name: string;
  species: string;
  breed: string;
  gender: string;
  color: string;
  birth_date: string | null;
  weight_kg: number | null;
  notes: string;
  member_code: string;
}

export interface Service {
  id: string;
  name: string;
  description: string;
  price: number;
  duration_minutes: number;
  is_active: boolean;
}

export interface Product {
  id: string;
  name: string;
  sku: string;
  category: string;
  price: number;
  cost_price: number;
  stock: number;
  min_stock: number;
  unit: string;
  is_active: boolean;
  low_stock: boolean;
}

export interface StockMovement {
  id: string;
  product_id: string;
  product_name: string;
  type: string;
  quantity: number;
  notes: string;
  created_by_name: string;
  created_at: string;
}

export interface Promo {
  id: string;
  name: string;
  description: string;
  type: 'percentage' | 'nominal' | 'min_purchase';
  value: number;
  applies_to: 'all' | 'category' | 'products';
  category_filter: string;
  min_purchase_amount: number;
  max_discount: number | null;
  start_date: string;
  end_date: string;
  is_active: boolean;
  is_stackable: boolean;
  product_ids: string[];
}

export interface MembershipType {
  id: string;
  name: string;
  description: string;
  service_id: string | null;
  service_name: string;
  total_sessions: number;
  price: number;
  normal_price: number;
  savings: number;
  validity_days: number;
  discount_percent: number;
  free_pickup: boolean;
  is_active: boolean;
}

export interface CustomerMembership {
  id: string;
  customer_id: string;
  customer_name: string;
  type_name: string;
  service_id: string | null;
  service_name: string;
  total_sessions: number;
  remaining_sessions: number;
  used_sessions: number;
  price_paid: number;
  purchased_at: string;
  expires_at: string;
  days_remaining: number;
  discount_percent: number;
  free_pickup: boolean;
  status: string;
}

export interface Appointment {
  id: string;
  customer_id: string;
  customer_name: string;
  customer_phone: string;
  pet_id: string;
  pet_name: string;
  pet_species: string;
  service_id: string;
  service_name: string;
  membership_id: string | null;
  groomer_id: string | null;
  groomer_name: string;
  scheduled_at: string;
  end_time: string;
  duration_minutes: number;
  status: 'pending' | 'confirmed' | 'in_progress' | 'done' | 'cancelled';
  price_snapshot: number;
  is_reward: boolean;
  is_membership: boolean;
  notes: string;
  cancel_reason: string;
  contacted_at: string | null;
}

export interface RewardStatus {
  enabled: boolean;
  threshold: number;
  paid_done: number;
  rewards_used: number;
  progress: number;
  eligible: boolean;
}

export interface GroomingRewardConfig {
  enabled: boolean;
  threshold: number;
}

export interface SaleItem {
  id: string;
  item_type: 'product' | 'service';
  product_id: string | null;
  service_id: string | null;
  item_name: string;
  unit_price: number;
  quantity: number;
  subtotal: number;
}

export interface Sale {
  id: string;
  invoice_no: string;
  customer_id: string | null;
  customer_name: string;
  pet_id: string | null;
  pet_name: string;
  subtotal: number;
  discount: number;
  member_discount: number;
  total: number;
  paid_amount: number;
  change_amount: number;
  payment_method: 'cash' | 'qris' | 'transfer';
  notes: string;
  cashier_name: string;
  created_at: string;
  items: SaleItem[];
}

export interface MemberScan {
  pet: Pet;
  customer: Customer;
  memberships: CustomerMembership[];
}

export interface ListMeta {
  total: number;
  page: number;
  per_page: number;
}
