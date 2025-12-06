package usecase

import (
	"context"
	"errors"
	"w3b-demo/pkg/dto"
)

type SysUseCase struct {
}

func NewSysUseCase() *SysUseCase {
	return &SysUseCase{}
}

func (uc *SysUseCase) GetSysInfo(ctx context.Context, req *dto.SysInfoRequest) (*dto.SysInfoResponse, error) {
	if req == nil {
		return nil, errors.New("req is nil")
	}

	status := true

	return &dto.SysInfoResponse{Status: status}, nil
}
