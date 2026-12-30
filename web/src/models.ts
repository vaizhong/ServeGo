export interface Billing {
  currency: string;
  amount_minor: number;
  period: string;
  due_on: string;
  expires_on: string;
  auto_renew: boolean;
}
export interface Address {
  label: string;
  value: string;
}
export interface ServerInput {
  name: string;
  provider: string;
  region: string;
  purpose: string;
  os: string;
  cpu: number;
  memory_mb: number;
  disk_gb: number;
  tags: string[];
  notes: string;
  status: "active" | "archived";
  ssh_host: string;
  ssh_port: number;
  ssh_user: string;
  addresses: Address[];
  billing: Billing;
}
export interface Server extends ServerInput {
  id: string;
  created_at: number;
  updated_at: number;
}
export interface Payment {
  id: string;
  server_id: string;
  server_name: string;
  amount_minor: number;
  currency: string;
  paid_on: string;
  next_due_on: string;
  expires_on: string;
  note: string;
  created_at: number;
}
export interface Credential {
  id: string;
  server_id: string;
  title: string;
  kind: "password" | "private_key";
  updated_at: number;
}
export interface RenewalEvent {
  server_id: string;
  name: string;
  kind: string;
  due_on: string;
  days: number;
  auto_renew: boolean;
  currency: string;
  amount_minor: number;
}
export interface Delivery {
  id: number;
  name: string;
  due_on: string;
  kind: string;
  status: string;
  attempts: number;
  last_error: string;
  sent_at: number;
}
export interface ReminderData {
  events: RenewalEvent[];
  deliveries: Delivery[];
}
export interface Session {
  demo: boolean;
  version?: string;
  initialized: boolean;
  authenticated: boolean;
  timezone: string;
  currencies: Record<string, number>;
  csrf?: string;
  username?: string;
  verified_until?: number;
  automatic_backup: boolean;
}
export interface NotificationConfig {
  enabled: boolean;
  configured: boolean;
  host: string;
}
export interface Audit {
  id: number;
  action: string;
  object_id: string;
  created_at: number;
}
