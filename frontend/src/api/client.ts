import type {
  ScanRequest,
  ScanResponse,
  GraphRequest,
  GraphResponse,
  BalanceResponse,
  AuthResponse,
  UserMarksResponse,
  UserNamesResponse,
  UserHistoryResponse,
  ENSResponse,
  GasAnalyticsResponse,
  TokenApprovalsResponse,
  DecodeResponse,
  RiskScoreResponse,
  ChainsResponse,
} from '../types';

const BASE_URL = '/api';

let authToken: string | null = localStorage.getItem('eth-sweeper-token');

export function setAuthToken(token: string | null) {
  authToken = token;
  if (token) {
    localStorage.setItem('eth-sweeper-token', token);
  } else {
    localStorage.removeItem('eth-sweeper-token');
  }
}

export function getAuthToken(): string | null {
  return authToken;
}

function headers(): Record<string, string> {
  const h: Record<string, string> = { 'Content-Type': 'application/json' };
  if (authToken) {
    h['Authorization'] = `Bearer ${authToken}`;
  }
  return h;
}

async function post<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify(body),
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Unknown error' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }

  return res.json();
}

async function get<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'GET',
    headers: headers(),
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Unknown error' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }

  return res.json();
}

async function del<T = void>(path: string): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'DELETE',
    headers: headers(),
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Unknown error' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }

  return res.json();
}

// Public API

export async function scanAddress(req: ScanRequest): Promise<ScanResponse> {
  return post<ScanResponse>('/scan', req);
}

export async function getGraph(req: GraphRequest): Promise<GraphResponse> {
  return post<GraphResponse>('/graph', req);
}

export async function getBalance(address: string, chain?: string): Promise<BalanceResponse> {
  return post<BalanceResponse>('/balance', { address, chain });
}

export async function getChains(): Promise<ChainsResponse> {
  return get<ChainsResponse>('/chains');
}

// Auth API

export async function register(email: string, password: string): Promise<AuthResponse> {
  return post<AuthResponse>('/auth/register', { email, password });
}

export async function login(email: string, password: string): Promise<AuthResponse> {
  return post<AuthResponse>('/auth/login', { email, password });
}

export async function getMe(): Promise<AuthResponse['user']> {
  return get<AuthResponse['user']>('/auth/me');
}

// User data API (require auth)

export async function getUserMarks(): Promise<UserMarksResponse> {
  return get<UserMarksResponse>('/user/marks');
}

export async function setUserMark(address: string, marked: boolean): Promise<void> {
  await post('/user/marks', { address, marked });
}

export async function getUserNames(): Promise<UserNamesResponse> {
  return get<UserNamesResponse>('/user/names');
}

export async function setUserName(address: string, name: string): Promise<void> {
  await post('/user/names', { address, name });
}

export async function getUserHistory(): Promise<UserHistoryResponse> {
  return get<UserHistoryResponse>('/user/history');
}

export async function addUserHistory(address: string): Promise<void> {
  await post('/user/history', { address });
}

export async function deleteAllUserMarks(): Promise<void> {
  await del('/user/marks');
}

// TODO: 待實作的 API

export async function resolveENS(name: string): Promise<ENSResponse> {
  return post<ENSResponse>('/resolve-ens', { name });
}

export async function exportCSV(address: string, category?: string, chain?: string): Promise<Blob> {
  const body: { address: string; category?: string; chain?: string } = { address };
  if (category) body.category = category;
  if (chain) body.chain = chain;
  const res = await fetch(`${BASE_URL}/export`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Unknown error' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }
  return res.blob();
}

export async function getGasAnalytics(address: string, chain?: string): Promise<GasAnalyticsResponse> {
  return post<GasAnalyticsResponse>('/gas-analytics', { address, chain });
}

export async function getTokenApprovals(address: string, chain?: string): Promise<TokenApprovalsResponse> {
  return post<TokenApprovalsResponse>('/token-approvals', { address, chain });
}

export async function getRiskScore(address: string, chain?: string): Promise<RiskScoreResponse> {
  return post<RiskScoreResponse>('/risk-score', { address, chain });
}

export async function decodeContract(txHash: string): Promise<DecodeResponse> {
  return post<DecodeResponse>('/contract-decode', { tx_hash: txHash });
}
