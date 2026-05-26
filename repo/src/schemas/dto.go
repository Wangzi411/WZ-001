package schemas

import "time"

type MerchantDTO struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Code          string `json:"code"`
	Category      string `json:"category"`
	Status        string `json:"status"`
	ContactPerson string `json:"contact_person"`
	ContactPhone  string `json:"contact_phone"`
}

type CategoryTemplateDTO struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Code         string `json:"code"`
	ParentID     string `json:"parent_id"`
	RequiredAttr string `json:"required_attr"`
	Status       string `json:"status"`
}

type ProductApplicationDTO struct {
	ID                string     `json:"id"`
	BatchID           string     `json:"batch_id"`
	MerchantID        string     `json:"merchant_id"`
	MerchantName      string     `json:"merchant_name,omitempty"`
	ProductName       string     `json:"product_name"`
	ProductCode       string     `json:"product_code"`
	CategoryID        string     `json:"category_id"`
	CategoryName      string     `json:"category_name,omitempty"`
	Status            string     `json:"status"`
	DataCompleteness  float64    `json:"data_completeness"`
	CurrentStage      string     `json:"current_stage"`
	SubmitterID       string     `json:"submitter_id"`
	SubmitterName     string     `json:"submitter_name"`
	SubmittedAt       *time.Time `json:"submitted_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type SKUDTO struct {
	ID             string  `json:"id"`
	ApplicationID string  `json:"application_id"`
	SKUCode        string  `json:"sku_code"`
	SKUName        string  `json:"sku_name"`
	Price          float64 `json:"price"`
	CostPrice      float64 `json:"cost_price"`
	MarketPrice    float64 `json:"market_price"`
	Stock          int     `json:"stock"`
	Attributes     string  `json:"attributes"`
	Status         string  `json:"status"`
}

type ProductImageDTO struct {
	ID            string     `json:"id"`
	ApplicationID string     `json:"application_id"`
	ImageType     string     `json:"image_type"`
	ImageURL      string     `json:"image_url"`
	ImageName     string     `json:"image_name"`
	Status        string     `json:"status"`
	RejectReason  string     `json:"reject_reason"`
	UploadedAt    time.Time  `json:"uploaded_at"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
}

type ReviewNodeDTO struct {
	ID            string     `json:"id"`
	ApplicationID string     `json:"application_id"`
	NodeType      string     `json:"node_type"`
	NodeName      string     `json:"node_name"`
	Status        string     `json:"status"`
	ReviewerID    string     `json:"reviewer_id"`
	ReviewerName  string     `json:"reviewer_name"`
	ReviewComment string     `json:"review_comment"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
}

type PriceRuleDTO struct {
	ID          string  `json:"id"`
	CategoryID  string  `json:"category_id"`
	RuleName    string  `json:"rule_name"`
	MinPrice    float64 `json:"min_price"`
	MaxPrice    float64 `json:"max_price"`
	MinDiscount float64 `json:"min_discount"`
	MaxDiscount float64 `json:"max_discount"`
	RiskLevel   string  `json:"risk_level"`
	Status      string  `json:"status"`
}

type ListingResultDTO struct {
	ID            string     `json:"id"`
	ApplicationID string     `json:"application_id"`
	BatchID       string     `json:"batch_id"`
	MerchantID    string     `json:"merchant_id"`
	Status        string     `json:"status"`
	ListingPrice  float64    `json:"listing_price"`
	ListingTime   *time.Time `json:"listing_time"`
	ProductURL    string     `json:"product_url"`
	ArchiveTime   *time.Time `json:"archive_time"`
}

type RejectRecordDTO struct {
	ID            string    `json:"id"`
	ApplicationID string    `json:"application_id"`
	BatchID       string    `json:"batch_id"`
	RejectType    string    `json:"reject_type"`
	RejectReason  string    `json:"reject_reason"`
	RejectNode    string    `json:"reject_node"`
	RejecterID    string    `json:"rejecter_id"`
	RejecterName  string    `json:"rejecter_name"`
	RejectedAt    time.Time `json:"rejected_at"`
}

type BatchDTO struct {
	ID            string    `json:"id"`
	BatchCode     string    `json:"batch_code"`
	BatchName     string    `json:"batch_name"`
	MerchantID    string    `json:"merchant_id"`
	MerchantName  string    `json:"merchant_name,omitempty"`
	Status        string    `json:"status"`
	TotalCount    int       `json:"total_count"`
	ApprovedCount int       `json:"approved_count"`
	RejectedCount int       `json:"rejected_count"`
	PendingCount  int       `json:"pending_count"`
	RiskLevel     string    `json:"risk_level"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateApplicationRequest struct {
	MerchantID   string      `json:"merchant_id"`
	ProductName  string      `json:"product_name"`
	ProductCode  string      `json:"product_code"`
	CategoryID   string      `json:"category_id"`
	SubmitterID  string      `json:"submitter_id"`
	SubmitterName string     `json:"submitter_name"`
	SKUs         []SKUDTO    `json:"skus"`
	Images       []ProductImageDTO `json:"images"`
}

type UpdateApplicationStatusRequest struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type ReviewRequest struct {
	ApplicationID string `json:"application_id"`
	NodeType      string `json:"node_type"`
	Status        string `json:"status"`
	ReviewComment string `json:"review_comment"`
	ReviewerID    string `json:"reviewer_id"`
	ReviewerName  string `json:"reviewer_name"`
}

type ImageReviewRequest struct {
	ApplicationID string `json:"application_id"`
	ID           string `json:"id"`
	Status       string `json:"status"`
	RejectReason string `json:"reject_reason"`
	ReviewerID   string `json:"reviewer_id"`
	ReviewerName string `json:"reviewer_name"`
}

type BatchStatistics struct {
	TotalBatches     int `json:"total_batches"`
	PendingBatches   int `json:"pending_batches"`
	ApprovedBatches  int `json:"approved_batches"`
	RejectedBatches int `json:"rejected_batches"`
	HighRiskBatches  int `json:"high_risk_batches"`
}

type ApplicationStatistics struct {
	TotalApplications   int     `json:"total_applications"`
	PendingApplications int     `json:"pending_applications"`
	ApprovedApplications int    `json:"approved_applications"`
	RejectedApplications int    `json:"rejected_applications"`
	AvgCompleteness    float64 `json:"avg_completeness"`
}

type DataScoreResponse struct {
	ApplicationID   string  `json:"application_id"`
	Score           float64 `json:"score"`
	CompleteFields  int     `json:"complete_fields"`
	TotalFields     int     `json:"total_fields"`
	MissingFields   []string `json:"missing_fields"`
}

type ListingRiskResponse struct {
	ApplicationID  string   `json:"application_id"`
	RiskLevel      string   `json:"risk_level"`
	RiskFactors    []string `json:"risk_factors"`
	PriceRisk      bool     `json:"price_risk"`
	ImageRisk      bool     `json:"image_risk"`
	CategoryRisk   bool     `json:"category_risk"`
	RequireConfirmation bool `json:"require_confirmation"`
}
