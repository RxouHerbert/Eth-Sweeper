export interface Transaction {
  hash: string;
  from: string;
  to: string;
  value: string;
  asset: string;
  category: string;
  block_number: string;
  timestamp: string;
}

export interface ScanRequest {
  address: string;
  page_size?: number;
  page_key?: string;
}

export interface ScanResponse {
  transactions: Transaction[];
  page_key: string;
  total: number;
}

export interface GraphRequest {
  address: string;
}

export interface GraphNode {
  id: string;
  label: string;
  is_center: boolean;
  is_contract: boolean;
  tag?: string;
  tag_name?: string;
  tx_count: number;
}

export interface GraphEdge {
  source: string;
  target: string;
  value: string;
  tx_count: number;
}

export interface GraphResponse {
  nodes: GraphNode[];
  edges: GraphEdge[];
}

export interface TokenBalance {
  symbol: string;
  name: string;
  balance: string;
}

export interface BalanceResponse {
  eth_balance: string;
  tokens: TokenBalance[];
}

// Auth types

export interface User {
  id: string;
  email: string;
  created_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface UserMarksResponse {
  marks: string[];
}

export interface UserNamesResponse {
  names: Record<string, string>;
}

export interface UserHistoryEntry {
  address: string;
  timestamp: number;
}

export interface UserHistoryResponse {
  history: UserHistoryEntry[];
}

export interface ENSResponse {
  address: string;
  name: string;
}

export interface GasMonthly {
  month: string;
  tx_count: number;
  gas_used: string;
  gas_spent: string;
}

export interface GasAnalyticsResponse {
  total_tx_count: number;
  total_gas_used: string;
  total_gas_spent: string;
  avg_gas_per_tx: string;
  max_gas_tx: string;
  max_gas_spent: string;
  monthly: GasMonthly[];
}
