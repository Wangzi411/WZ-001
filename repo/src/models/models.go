package models

import (
	"time"
)

type Merchant struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Code          string    `json:"code"`
	Category      string    `json:"category"`
	Status        string    `json:"status"`
	ContactPerson string    `json:"contact_person"`
	ContactPhone  string    `json:"contact_phone"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CategoryTemplate struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	ParentID    string    `json:"parent_id"`
	RequiredAttr string   `json:"required_attr"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ProductApplication struct {
	ID              string    `json:"id"`
	BatchID         string    `json:"batch_id"`
	MerchantID      string    `json:"merchant_id"`
	ProductName     string    `json:"product_name"`
	ProductCode     string    `json:"product_code"`
	CategoryID      string    `json:"category_id"`
	Status          string    `json:"status"`
	DataCompleteness float64  `json:"data_completeness"`
	CurrentStage    string    `json:"current_stage"`
	SubmitterID     string    `json:"submitter_id"`
	SubmitterName   string    `json:"submitter_name"`
	SubmittedAt     *time.Time `json:"submitted_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type SKU struct {
	ID                string    `json:"id"`
	ApplicationID    string    `json:"application_id"`
	SKUCode           string    `json:"sku_code"`
	SKUName           string    `json:"sku_name"`
	Price             float64   `json:"price"`
	CostPrice         float64   `json:"cost_price"`
	MarketPrice       float64   `json:"market_price"`
	Stock             int       `json:"stock"`
	Attributes        string    `json:"attributes"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type ProductImage struct {
	ID            string    `json:"id"`
	ApplicationID string    `json:"application_id"`
	ImageType     string    `json:"image_type"`
	ImageURL      string    `json:"image_url"`
	ImageName     string    `json:"image_name"`
	Status        string    `json:"status"`
	RejectReason  string    `json:"reject_reason"`
	UploadedAt    time.Time `json:"uploaded_at"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ReviewNode struct {
	ID            string    `json:"id"`
	ApplicationID string    `json:"application_id"`
	NodeType      string    `json:"node_type"`
	NodeName      string    `json:"node_name"`
	Status        string    `json:"status"`
	ReviewerID    string    `json:"reviewer_id"`
	ReviewerName  string    `json:"reviewer_name"`
	ReviewComment string    `json:"review_comment"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PriceRule struct {
	ID            string    `json:"id"`
	CategoryID    string    `json:"category_id"`
	RuleName      string    `json:"rule_name"`
	MinPrice      float64   `json:"min_price"`
	MaxPrice      float64   `json:"max_price"`
	MinDiscount   float64   `json:"min_discount"`
	MaxDiscount   float64   `json:"max_discount"`
	RiskLevel     string    `json:"risk_level"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ListingResult struct {
	ID              string    `json:"id"`
	ApplicationID   string    `json:"application_id"`
	BatchID         string    `json:"batch_id"`
	MerchantID      string    `json:"merchant_id"`
	Status          string    `json:"status"`
	ListingPrice    float64   `json:"listing_price"`
	ListingTime     *time.Time `json:"listing_time"`
	ProductURL      string    `json:"product_url"`
	ArchiveTime     *time.Time `json:"archive_time"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type RejectRecord struct {
	ID            string    `json:"id"`
	ApplicationID string    `json:"application_id"`
	BatchID       string    `json:"batch_id"`
	RejectType    string    `json:"reject_type"`
	RejectReason  string    `json:"reject_reason"`
	RejectNode    string    `json:"reject_node"`
	RejecterID    string    `json:"rejecter_id"`
	RejecterName  string    `json:"rejecter_name"`
	RejectedAt    time.Time `json:"rejected_at"`
	CreatedAt     time.Time `json:"created_at"`
}

type Batch struct {
	ID            string    `json:"id"`
	BatchCode     string    `json:"batch_code"`
	BatchName     string    `json:"batch_name"`
	MerchantID    string    `json:"merchant_id"`
	Status        string    `json:"status"`
	TotalCount    int       `json:"total_count"`
	ApprovedCount int       `json:"approved_count"`
	RejectedCount int       `json:"rejected_count"`
	PendingCount  int       `json:"pending_count"`
	RiskLevel     string    `json:"risk_level"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
