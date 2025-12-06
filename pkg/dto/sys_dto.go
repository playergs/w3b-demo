package dto

type SysInfoRequest struct {
	SysId string `form:"sysId" json:"sysId" binding:"required"`
}

type SysInfoResponse struct {
	Status bool `json:"status"`
}
