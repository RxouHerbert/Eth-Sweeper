package handler

import (
	"eth-sweeper/model"
	"eth-sweeper/service"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	clientFactory *service.ClientFactory
	graph         *service.GraphService
	ens           *service.ENSService
	csv           *service.CSVService
	gas           *service.GasService
	approvals     *service.ApprovalsService
	decode        *service.DecodeService
	risk          *service.RiskService
}

func NewHandler(clientFactory *service.ClientFactory, graph *service.GraphService, ens *service.ENSService, csv *service.CSVService, gas *service.GasService, approvals *service.ApprovalsService, decode *service.DecodeService, risk *service.RiskService) *Handler {
	return &Handler{
		clientFactory: clientFactory,
		graph:         graph,
		ens:           ens,
		csv:           csv,
		gas:           gas,
		approvals:     approvals,
		decode:        decode,
		risk:          risk,
	}
}

func (h *Handler) ScanAddress(c *gin.Context) {
	var req model.ScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	client := h.clientFactory.GetClientOrDefault(req.Chain)
	resp, err := client.GetTransactions(req.Address, req.PageKey, req.PageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch transactions: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetGraph(c *gin.Context) {
	var req model.GraphRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	client := h.clientFactory.GetClientOrDefault(req.Chain)
	graphService := service.NewGraphService(client)
	resp, err := graphService.BuildGraph(req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to build graph: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetBalance(c *gin.Context) {
	var req model.BalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	client := h.clientFactory.GetClientOrDefault(req.Chain)
	resp, err := client.GetBalance(req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch balance: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// POST /api/resolve-ens — ENS 名稱解析
func (h *Handler) ResolveENS(c *gin.Context) {
	var req model.ENSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	address, err := h.ens.Resolve(req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.ENSResponse{
		Address: address,
		Name:    req.Name,
	})
}

// POST /api/export — 匯出交易紀錄為 CSV
func (h *Handler) ExportCSV(c *gin.Context) {
	var req struct {
		Address  string `json:"address" binding:"required"`
		Category string `json:"category"`
		Chain    string `json:"chain"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	client := h.clientFactory.GetClientOrDefault(req.Chain)
	csvService := service.NewCSVService(client)
	data, err := csvService.Export(req.Address, req.Category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to export CSV: " + err.Error()})
		return
	}

	filename := fmt.Sprintf("eth-sweeper-%s.csv", req.Address[:10])
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}

// POST /api/gas-analytics — Gas 使用分析
func (h *Handler) GetGasAnalytics(c *gin.Context) {
	var req model.GasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	client := h.clientFactory.GetClientOrDefault(req.Chain)
	gasService := service.NewGasService(client)
	resp, err := gasService.Analyze(req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to analyze gas: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// POST /api/token-approvals — 代幣授權檢查
func (h *Handler) GetTokenApprovals(c *gin.Context) {
	var req model.ApprovalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	client := h.clientFactory.GetClientOrDefault(req.Chain)
	approvalsService := service.NewApprovalsService(client)
	resp, err := approvalsService.GetApprovals(req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch token approvals: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// POST /api/risk-score — 地址風險評分
func (h *Handler) GetRiskScore(c *gin.Context) {
	var req model.RiskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	client := h.clientFactory.GetClientOrDefault(req.Chain)
	riskService := service.NewRiskService(client)
	resp, err := riskService.Evaluate(req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to evaluate risk score: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// POST /api/contract-decode — 合約互動解碼
func (h *Handler) DecodeContract(c *gin.Context) {
	var req model.DecodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.TxHash = strings.TrimSpace(req.TxHash)
	if len(req.TxHash) != 66 || !strings.HasPrefix(req.TxHash, "0x") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction hash"})
		return
	}

	resp, err := h.decode.Decode(req.TxHash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode contract call: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GET /api/chains — 取得支援的鏈列表
func (h *Handler) GetChains(c *gin.Context) {
	chains := service.GetSupportedChains()
	resp := make([]model.ChainInfoResponse, len(chains))
	for i, ch := range chains {
		resp[i] = model.ChainInfoResponse{
			Name:        ch.Name,
			ChainID:     ch.ChainID,
			DisplayName: ch.DisplayName,
			NativeToken: ch.NativeToken,
			ExplorerURL: ch.ExplorerURL,
		}
	}
	c.JSON(http.StatusOK, model.ChainsResponse{Chains: resp})
}

// POST /api/top-holders — 代幣大戶排行
func (h *Handler) GetTopHolders(c *gin.Context) {
	var req model.TopHoldersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.TokenAddress = strings.ToLower(strings.TrimSpace(req.TokenAddress))
	if !isValidEthAddress(req.TokenAddress) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid token contract address"})
		return
	}

	client := h.clientFactory.GetClientOrDefault(req.Chain)
	holdersService := service.NewHoldersService(client)
	resp, err := holdersService.GetTopHolders(req.TokenAddress)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch top holders: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GET /api/influencers — 影響力人物列表
func (h *Handler) GetInfluencers(c *gin.Context) {
	influencers := service.GetInfluencers()
	c.JSON(http.StatusOK, model.InfluencersResponse{Influencers: influencers})
}

func isValidEthAddress(addr string) bool {
	if len(addr) != 42 {
		return false
	}
	if !strings.HasPrefix(addr, "0x") {
		return false
	}
	for _, c := range addr[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
