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
  chain?: string;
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
  chain?: string;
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
  wallet_address: string;
  created_at: string;
}

export interface NonceResponse {
  nonce: string;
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

// Token approval types
export interface TokenApproval {
  token: string;
  token_name: string;
  token_symbol: string;
  spender: string;
  spender_name: string;
  allowance: string;
  is_unlimited: boolean;
  tx_hash: string;
  timestamp: string;
}

export interface TokenApprovalsResponse {
  approvals: TokenApproval[];
  total_count: number;
  unlimited_count: number;
}

// Contract decode types
export interface DecodedFunction {
  selector: string;
  signature: string;
  name: string;
}

export interface DecodeResponse {
  tx_hash: string;
  to: string;
  input_data: string;
  function: DecodedFunction | null;
}

// Risk score types
export interface RiskFactor {
  name: string;
  score: number;
  detail: string;
}

export interface RiskScoreResponse {
  address: string;
  score: number;
  level: string;
  factors: RiskFactor[];
}

// Chain types
export interface ChainInfo {
  name: string;
  chain_id: string;
  display_name: string;
  native_token: string;
  explorer_url: string;
}

export interface ChainsResponse {
  chains: ChainInfo[];
}

// WebSocket types
export interface WSMessage {
  type: string;
  payload: unknown;
}

export interface WSTxUpdate {
  address: string;
  chain: string;
  transactions: Transaction[];
}

// Top Holders types
export interface HolderEntry {
  address: string;
  balance: string;
  rank: number;
}

export interface TopHoldersResponse {
  token_address: string;
  token_name: string;
  token_symbol: string;
  holders: HolderEntry[];
  total_transfers_analyzed: number;
}

// Influencer types
export interface InfluencerWallet {
  address: string;
  chain: string;
  label: string;
}

export interface Influencer {
  name: string;
  description: string;
  wallets: InfluencerWallet[];
  x_url: string;
}

export interface InfluencersResponse {
  influencers: Influencer[];
}
