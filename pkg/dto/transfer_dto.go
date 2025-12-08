package dto

type TransferRequest struct {
	Chain string `json:"chain" binding:"required,oneof=test ethereum bsc polygon"`
	To    string `json:"to" binding:"required"`
	Value string `json:"value_wei" binding:"required"`
}

type TransferResponse struct {
	TxHash string `json:"tx_hash"`
	Chain  string `json:"chain"`
	From   string `json:"from"`
	To     string `json:"to"`
	Value  string `json:"value_wei"`
}
