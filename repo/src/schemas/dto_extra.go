package schemas

import "time"

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code,omitempty"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PaginatedRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

type PaginatedResponse struct {
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Data     interface{} `json:"data"`
}

type HealthCheckResponse struct {
	Status   string    `json:"status"`
	Time     time.Time `json:"time"`
	Database string    `json:"database"`
}

type ApplicationFilter struct {
	Status      string `json:"status,omitempty"`
	Stage       string `json:"stage,omitempty"`
	MerchantID  string `json:"merchant_id,omitempty"`
	CategoryID  string `json:"category_id,omitempty"`
	BatchID     string `json:"batch_id,omitempty"`
	MinComplete float64 `json:"min_completeness,omitempty"`
	MaxComplete float64 `json:"max_completeness,omitempty"`
}

type BatchFilter struct {
	Status     string `json:"status,omitempty"`
	RiskLevel  string `json:"risk_level,omitempty"`
	MerchantID string `json:"merchant_id,omitempty"`
}

type DateRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}
