package handler

import (
	"net/http"

	"log/slog"

	"github.com/gin-gonic/gin"

	"w3b-demo/internal/usecase"
	"w3b-demo/pkg/dto"
)

type TransferHandler struct {
	usecase *usecase.TransferUsecase
}

func NewTransferHandler(usecase *usecase.TransferUsecase) *TransferHandler {
	return &TransferHandler{usecase: usecase}
}

func (h *TransferHandler) Post(c *gin.Context) {
	var req dto.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Warn("Invalid request", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.usecase.Execute(c, req)
	if err != nil {
		slog.Error("Transfer failed", "chain", req.Chain, "to", req.To, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	slog.Info("Transfer succeeded", "tx_hash", resp.TxHash, "chain", resp.Chain)
	c.JSON(http.StatusOK, resp)
}
