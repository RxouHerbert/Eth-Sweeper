package model

import "encoding/json"

type Transaction struct {
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
	Asset       string `json:"asset"`
	Category    string `json:"category"`
	BlockNumber string `json:"block_number"`
	Timestamp   string `json:"timestamp"`
}

type ScanRequest struct {
	Address  string `json:"address" binding:"required"`
	Chain    string `json:"chain"`
	PageSize int    `json:"page_size"`
	PageKey  string `json:"page_key"`
}

type ScanResponse struct {
	Transactions []Transaction `json:"transactions"`
	PageKey      string        `json:"page_key"`
	Total        int           `json:"total"`
}

type GraphRequest struct {
	Address string `json:"address" binding:"required"`
	Chain   string `json:"chain"`
}

type GraphNode struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	IsCenter   bool   `json:"is_center"`
	IsContract bool   `json:"is_contract"`
	Tag        string `json:"tag,omitempty"`
	TagName    string `json:"tag_name,omitempty"`
	TxCount    int    `json:"tx_count"`
}

type GraphEdge struct {
	Source  string `json:"source"`
	Target  string `json:"target"`
	Value   string `json:"value"`
	TxCount int    `json:"tx_count"`
}

type GraphResponse struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

type BalanceRequest struct {
	Address string `json:"address" binding:"required"`
	Chain   string `json:"chain"`
}

type TokenBalance struct {
	Symbol  string `json:"symbol"`
	Name    string `json:"name"`
	Balance string `json:"balance"`
}

type BalanceResponse struct {
	EthBalance string         `json:"eth_balance"`
	Tokens     []TokenBalance `json:"tokens"`
}

type EtherscanTokenInfo struct {
	TokenName    string `json:"TokenName"`
	TokenSymbol  string `json:"TokenSymbol"`
	TokenDecimal string `json:"TokenDecimal"`
	Balance      string `json:"balance"`
}

// Etherscan API types

type EtherscanResponse struct {
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Result  json.RawMessage `json:"result"`
}

type EtherscanNormalTx struct {
	BlockNumber string `json:"blockNumber"`
	TimeStamp   string `json:"timeStamp"`
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
	IsError     string `json:"isError"`
	GasUsed     string `json:"gasUsed"`
	GasPrice    string `json:"gasPrice"`
}

type EtherscanInternalTx struct {
	BlockNumber string `json:"blockNumber"`
	TimeStamp   string `json:"timeStamp"`
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
	IsError     string `json:"isError"`
}

type EtherscanTokenTx struct {
	BlockNumber  string `json:"blockNumber"`
	TimeStamp    string `json:"timeStamp"`
	Hash         string `json:"hash"`
	From         string `json:"from"`
	To           string `json:"to"`
	Value        string `json:"value"`
	TokenName    string `json:"tokenName"`
	TokenSymbol  string `json:"tokenSymbol"`
	TokenDecimal string `json:"tokenDecimal"`
}

type EtherscanNFTTx struct {
	BlockNumber string `json:"blockNumber"`
	TimeStamp   string `json:"timeStamp"`
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	TokenID     string `json:"tokenID"`
	TokenName   string `json:"tokenName"`
	TokenSymbol string `json:"tokenSymbol"`
}

// Auth types

type User struct {
	ID            string `json:"id" bson:"_id,omitempty"`
	WalletAddress string `json:"wallet_address" bson:"wallet_address"`
	Nonce         string `json:"-" bson:"nonce"`
	CreatedAt     string `json:"created_at" bson:"created_at"`
}

type NonceRequest struct {
	Address string `form:"address" binding:"required"`
}

type NonceResponse struct {
	Nonce string `json:"nonce"`
}

type VerifyRequest struct {
	Address   string `json:"address" binding:"required"`
	Signature string `json:"signature" binding:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// User data types

type UserMark struct {
	ID      string `json:"id" bson:"_id,omitempty"`
	UserID  string `json:"user_id" bson:"user_id"`
	Address string `json:"address" bson:"address"`
}

type UserName struct {
	ID      string `json:"id" bson:"_id,omitempty"`
	UserID  string `json:"user_id" bson:"user_id"`
	Address string `json:"address" bson:"address"`
	Name    string `json:"name" bson:"name"`
}

type UserHistory struct {
	ID        string `json:"id" bson:"_id,omitempty"`
	UserID    string `json:"user_id" bson:"user_id"`
	Address   string `json:"address" bson:"address"`
	Timestamp int64  `json:"timestamp" bson:"timestamp"`
}

type UserMarksResponse struct {
	Marks []string `json:"marks"`
}

type UserNamesResponse struct {
	Names map[string]string `json:"names"`
}

type UserHistoryResponse struct {
	History []UserHistoryEntry `json:"history"`
}

type UserHistoryEntry struct {
	Address   string `json:"address"`
	Timestamp int64  `json:"timestamp"`
}

type SetMarkRequest struct {
	Address string `json:"address" binding:"required"`
	Marked  bool   `json:"marked"`
}

type SetNameRequest struct {
	Address string `json:"address" binding:"required"`
	Name    string `json:"name"`
}

// Gas analytics types

type GasRequest struct {
	Address string `json:"address" binding:"required"`
	Chain   string `json:"chain"`
}

type GasMonthly struct {
	Month    string `json:"month"`
	TxCount  int    `json:"tx_count"`
	GasUsed  string `json:"gas_used"`
	GasSpent string `json:"gas_spent"`
}

type GasAnalyticsResponse struct {
	TotalTxCount  int          `json:"total_tx_count"`
	TotalGasUsed  string       `json:"total_gas_used"`
	TotalGasSpent string       `json:"total_gas_spent"`
	AvgGasPerTx   string       `json:"avg_gas_per_tx"`
	MaxGasTx      string       `json:"max_gas_tx"`
	MaxGasSpent   string       `json:"max_gas_spent"`
	Monthly       []GasMonthly `json:"monthly"`
}

// Token Approvals types

type ApprovalRequest struct {
	Address string `json:"address" binding:"required"`
	Chain   string `json:"chain"`
}

type TokenApproval struct {
	Token       string `json:"token"`
	TokenName   string `json:"token_name"`
	TokenSymbol string `json:"token_symbol"`
	Spender     string `json:"spender"`
	SpenderName string `json:"spender_name,omitempty"`
	Allowance   string `json:"allowance"`
	IsUnlimited bool   `json:"is_unlimited"`
	TxHash      string `json:"tx_hash"`
	Timestamp   string `json:"timestamp"`
}

type TokenApprovalsResponse struct {
	Approvals      []TokenApproval `json:"approvals"`
	TotalCount     int             `json:"total_count"`
	UnlimitedCount int             `json:"unlimited_count"`
}

// Contract Decode types

type DecodeRequest struct {
	TxHash string `json:"tx_hash" binding:"required"`
}

type DecodedFunction struct {
	Selector  string `json:"selector"`
	Signature string `json:"signature"`
	Name      string `json:"name"`
}

type DecodeResponse struct {
	TxHash    string           `json:"tx_hash"`
	To        string           `json:"to"`
	InputData string           `json:"input_data"`
	Function  *DecodedFunction `json:"function"`
}

// Risk Score types

type RiskRequest struct {
	Address string `json:"address" binding:"required"`
	Chain   string `json:"chain"`
}

type RiskFactor struct {
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Detail string `json:"detail"`
}

type RiskScoreResponse struct {
	Address string       `json:"address"`
	Score   int          `json:"score"`
	Level   string       `json:"level"`
	Factors []RiskFactor `json:"factors"`
}

// ENS types

type ENSRequest struct {
	Name string `json:"name" binding:"required"`
}

type ENSResponse struct {
	Address string `json:"address"`
	Name    string `json:"name"`
}

// Chain types

type ChainsResponse struct {
	Chains []ChainInfoResponse `json:"chains"`
}

type ChainInfoResponse struct {
	Name        string `json:"name"`
	ChainID     string `json:"chain_id"`
	DisplayName string `json:"display_name"`
	NativeToken string `json:"native_token"`
	ExplorerURL string `json:"explorer_url"`
}

// Top Holders types

type TopHoldersRequest struct {
	TokenAddress string `json:"token_address" binding:"required"`
	Chain        string `json:"chain"`
}

type HolderEntry struct {
	Address string `json:"address"`
	Balance string `json:"balance"`
	Rank    int    `json:"rank"`
}

type TopHoldersResponse struct {
	TokenAddress           string        `json:"token_address"`
	TokenName              string        `json:"token_name"`
	TokenSymbol            string        `json:"token_symbol"`
	Holders                []HolderEntry `json:"holders"`
	TotalTransfersAnalyzed int           `json:"total_transfers_analyzed"`
}

// Influencer types

type InfluencerWallet struct {
	Address string `json:"address"`
	Chain   string `json:"chain"`
	Label   string `json:"label"`
}

type Influencer struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Wallets     []InfluencerWallet `json:"wallets"`
	XURL        string             `json:"x_url"`
}

type InfluencersResponse struct {
	Influencers []Influencer `json:"influencers"`
}
