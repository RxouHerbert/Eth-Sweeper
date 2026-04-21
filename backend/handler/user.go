package handler

import (
	"eth-sweeper/model"
	"eth-sweeper/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetMarks(c *gin.Context) {
	userID := c.GetString("wallet_address")

	marks, err := h.userService.GetMarks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch marks: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.UserMarksResponse{Marks: marks})
}

func (h *UserHandler) SetMark(c *gin.Context) {
	userID := c.GetString("wallet_address")

	var req model.SetMarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if err := h.userService.SetMark(userID, req.Address, req.Marked); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update mark: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *UserHandler) GetNames(c *gin.Context) {
	userID := c.GetString("wallet_address")

	names, err := h.userService.GetNames(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch names: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.UserNamesResponse{Names: names})
}

func (h *UserHandler) SetName(c *gin.Context) {
	userID := c.GetString("wallet_address")

	var req model.SetNameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if err := h.userService.SetName(userID, req.Address, req.Name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *UserHandler) GetHistory(c *gin.Context) {
	userID := c.GetString("wallet_address")

	history, err := h.userService.GetHistory(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.UserHistoryResponse{History: history})
}

func (h *UserHandler) AddHistory(c *gin.Context) {
	userID := c.GetString("wallet_address")

	var req struct {
		Address string `json:"address" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if err := h.userService.AddHistory(userID, req.Address); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add history: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *UserHandler) DeleteAllMarks(c *gin.Context) {
	userID := c.GetString("wallet_address")

	if err := h.userService.DeleteAllMarks(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete marks: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}
