package handler

import (
	"net/http"
	"w3b-demo/internal/usecase"
	"w3b-demo/pkg/dto"

	"github.com/gin-gonic/gin"
)

type SysHandler struct {
	SysUseCase *usecase.SysUseCase
}

func NewSysHandler(sysUseCase *usecase.SysUseCase) *SysHandler {
	return &SysHandler{
		SysUseCase: sysUseCase,
	}
}

func (h *SysHandler) GetSysInfo(c *gin.Context) {
	var req dto.SysInfoRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	info, err := h.SysUseCase.GetSysInfo(c, &req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, info)
}
