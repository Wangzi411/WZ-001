package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"merchant-product-workflow/src/db"
	"merchant-product-workflow/src/models"
	"merchant-product-workflow/src/schemas"
)

type MerchantRepository struct{}

func NewMerchantRepository() *MerchantRepository {
	return &MerchantRepository{}
}

func (r *MerchantRepository) Create(ctx context.Context, merchant *models.Merchant) error {
	query := `
		INSERT INTO merchants (id, name, code, category, status, contact_person, contact_phone, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := db.Pool.Exec(ctx, query,
		merchant.ID, merchant.Name, merchant.Code, merchant.Category,
		merchant.Status, merchant.ContactPerson, merchant.ContactPhone,
		merchant.CreatedAt, merchant.UpdatedAt)
	return err
}

func (r *MerchantRepository) GetByID(ctx context.Context, id string) (*models.Merchant, error) {
	query := `SELECT id, name, code, category, status, contact_person, contact_phone, created_at, updated_at FROM merchants WHERE id = $1`
	merchant := &models.Merchant{}
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&merchant.ID, &merchant.Name, &merchant.Code, &merchant.Category,
		&merchant.Status, &merchant.ContactPerson, &merchant.ContactPhone,
		&merchant.CreatedAt, &merchant.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return merchant, err
}

func (r *MerchantRepository) GetAll(ctx context.Context) ([]models.Merchant, error) {
	query := `SELECT id, name, code, category, status, contact_person, contact_phone, created_at, updated_at FROM merchants ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var merchants []models.Merchant
	for rows.Next() {
		var m models.Merchant
		err := rows.Scan(&m.ID, &m.Name, &m.Code, &m.Category, &m.Status,
			&m.ContactPerson, &m.ContactPhone, &m.CreatedAt, &m.UpdatedAt)
		if err != nil {
			return nil, err
		}
		merchants = append(merchants, m)
	}
	return merchants, nil
}

func (r *MerchantRepository) ToDTO(m *models.Merchant) *schemas.MerchantDTO {
	if m == nil {
		return nil
	}
	return &schemas.MerchantDTO{
		ID:            m.ID,
		Name:          m.Name,
		Code:          m.Code,
		Category:      m.Category,
		Status:        m.Status,
		ContactPerson: m.ContactPerson,
		ContactPhone:  m.ContactPhone,
	}
}

type CategoryTemplateRepository struct{}

func NewCategoryTemplateRepository() *CategoryTemplateRepository {
	return &CategoryTemplateRepository{}
}

func (r *CategoryTemplateRepository) Create(ctx context.Context, ct *models.CategoryTemplate) error {
	query := `
		INSERT INTO category_templates (id, name, code, parent_id, required_attr, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := db.Pool.Exec(ctx, query,
		ct.ID, ct.Name, ct.Code, ct.ParentID, ct.RequiredAttr, ct.Status, ct.CreatedAt, ct.UpdatedAt)
	return err
}

func (r *CategoryTemplateRepository) GetByID(ctx context.Context, id string) (*models.CategoryTemplate, error) {
	query := `SELECT id, name, code, parent_id, required_attr, status, created_at, updated_at FROM category_templates WHERE id = $1`
	ct := &models.CategoryTemplate{}
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&ct.ID, &ct.Name, &ct.Code, &ct.ParentID, &ct.RequiredAttr, &ct.Status, &ct.CreatedAt, &ct.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return ct, err
}

func (r *CategoryTemplateRepository) GetAll(ctx context.Context) ([]models.CategoryTemplate, error) {
	query := `SELECT id, name, code, parent_id, required_attr, status, created_at, updated_at FROM category_templates ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []models.CategoryTemplate
	for rows.Next() {
		var ct models.CategoryTemplate
		err := rows.Scan(&ct.ID, &ct.Name, &ct.Code, &ct.ParentID, &ct.RequiredAttr, &ct.Status, &ct.CreatedAt, &ct.UpdatedAt)
		if err != nil {
			return nil, err
		}
		templates = append(templates, ct)
	}
	return templates, nil
}

func (r *CategoryTemplateRepository) ToDTO(ct *models.CategoryTemplate) *schemas.CategoryTemplateDTO {
	if ct == nil {
		return nil
	}
	return &schemas.CategoryTemplateDTO{
		ID:           ct.ID,
		Name:         ct.Name,
		Code:         ct.Code,
		ParentID:     ct.ParentID,
		RequiredAttr: ct.RequiredAttr,
		Status:       ct.Status,
	}
}

type BatchRepository struct{}

func NewBatchRepository() *BatchRepository {
	return &BatchRepository{}
}

func (r *BatchRepository) Create(ctx context.Context, batch *models.Batch) error {
	query := `
		INSERT INTO batches (id, batch_code, batch_name, merchant_id, status, total_count, approved_count, rejected_count, pending_count, risk_level, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := db.Pool.Exec(ctx, query,
		batch.ID, batch.BatchCode, batch.BatchName, batch.MerchantID, batch.Status,
		batch.TotalCount, batch.ApprovedCount, batch.RejectedCount, batch.PendingCount,
		batch.RiskLevel, batch.CreatedAt, batch.UpdatedAt)
	return err
}

func (r *BatchRepository) GetByID(ctx context.Context, id string) (*models.Batch, error) {
	query := `SELECT id, batch_code, batch_name, merchant_id, status, total_count, approved_count, rejected_count, pending_count, risk_level, created_at, updated_at FROM batches WHERE id = $1`
	batch := &models.Batch{}
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&batch.ID, &batch.BatchCode, &batch.BatchName, &batch.MerchantID, &batch.Status,
		&batch.TotalCount, &batch.ApprovedCount, &batch.RejectedCount, &batch.PendingCount,
		&batch.RiskLevel, &batch.CreatedAt, &batch.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return batch, err
}

func (r *BatchRepository) GetAll(ctx context.Context) ([]models.Batch, error) {
	query := `SELECT id, batch_code, batch_name, merchant_id, status, total_count, approved_count, rejected_count, pending_count, risk_level, created_at, updated_at FROM batches ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var batches []models.Batch
	for rows.Next() {
		var b models.Batch
		err := rows.Scan(&b.ID, &b.BatchCode, &b.BatchName, &b.MerchantID, &b.Status,
			&b.TotalCount, &b.ApprovedCount, &b.RejectedCount, &b.PendingCount,
			&b.RiskLevel, &b.CreatedAt, &b.UpdatedAt)
		if err != nil {
			return nil, err
		}
		batches = append(batches, b)
	}
	return batches, nil
}

func (r *BatchRepository) Update(ctx context.Context, batch *models.Batch) error {
	query := `
		UPDATE batches SET batch_name=$1, status=$2, total_count=$3, approved_count=$4, 
		rejected_count=$5, pending_count=$6, risk_level=$7, updated_at=$8 WHERE id=$9
	`
	_, err := db.Pool.Exec(ctx, query,
		batch.BatchName, batch.Status, batch.TotalCount, batch.ApprovedCount,
		batch.RejectedCount, batch.PendingCount, batch.RiskLevel, time.Now(), batch.ID)
	return err
}

func (r *BatchRepository) ToDTO(b *models.Batch, merchantName string) *schemas.BatchDTO {
	if b == nil {
		return nil
	}
	return &schemas.BatchDTO{
		ID:            b.ID,
		BatchCode:     b.BatchCode,
		BatchName:     b.BatchName,
		MerchantID:    b.MerchantID,
		MerchantName:  merchantName,
		Status:        b.Status,
		TotalCount:    b.TotalCount,
		ApprovedCount: b.ApprovedCount,
		RejectedCount: b.RejectedCount,
		PendingCount:  b.PendingCount,
		RiskLevel:     b.RiskLevel,
		CreatedAt:     b.CreatedAt,
		UpdatedAt:     b.UpdatedAt,
	}
}

type ProductApplicationRepository struct{}

func NewProductApplicationRepository() *ProductApplicationRepository {
	return &ProductApplicationRepository{}
}

func (r *ProductApplicationRepository) Create(ctx context.Context, app *models.ProductApplication) error {
	query := `
		INSERT INTO product_applications (id, batch_id, merchant_id, product_name, product_code, category_id, status, data_completeness, current_stage, submitter_id, submitter_name, submitted_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`
	_, err := db.Pool.Exec(ctx, query,
		app.ID, app.BatchID, app.MerchantID, app.ProductName, app.ProductCode, app.CategoryID,
		app.Status, app.DataCompleteness, app.CurrentStage, app.SubmitterID, app.SubmitterName,
		app.SubmittedAt, app.CreatedAt, app.UpdatedAt)
	return err
}

func (r *ProductApplicationRepository) GetByID(ctx context.Context, id string) (*models.ProductApplication, error) {
	query := `SELECT id, batch_id, merchant_id, product_name, product_code, category_id, status, data_completeness, current_stage, submitter_id, submitter_name, submitted_at, created_at, updated_at FROM product_applications WHERE id = $1`
	app := &models.ProductApplication{}
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&app.ID, &app.BatchID, &app.MerchantID, &app.ProductName, &app.ProductCode, &app.CategoryID,
		&app.Status, &app.DataCompleteness, &app.CurrentStage, &app.SubmitterID, &app.SubmitterName,
		&app.SubmittedAt, &app.CreatedAt, &app.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return app, err
}

func (r *ProductApplicationRepository) GetAll(ctx context.Context) ([]models.ProductApplication, error) {
	query := `SELECT id, batch_id, merchant_id, product_name, product_code, category_id, status, data_completeness, current_stage, submitter_id, submitter_name, submitted_at, created_at, updated_at FROM product_applications ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.ProductApplication
	for rows.Next() {
		var app models.ProductApplication
		err := rows.Scan(&app.ID, &app.BatchID, &app.MerchantID, &app.ProductName, &app.ProductCode,
			&app.CategoryID, &app.Status, &app.DataCompleteness, &app.CurrentStage, &app.SubmitterID,
			&app.SubmitterName, &app.SubmittedAt, &app.CreatedAt, &app.UpdatedAt)
		if err != nil {
			return nil, err
		}
		apps = append(apps, app)
	}
	return apps, nil
}

func (r *ProductApplicationRepository) GetByBatchID(ctx context.Context, batchID string) ([]models.ProductApplication, error) {
	query := `SELECT id, batch_id, merchant_id, product_name, product_code, category_id, status, data_completeness, current_stage, submitter_id, submitter_name, submitted_at, created_at, updated_at FROM product_applications WHERE batch_id = $1 ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.ProductApplication
	for rows.Next() {
		var app models.ProductApplication
		err := rows.Scan(&app.ID, &app.BatchID, &app.MerchantID, &app.ProductName, &app.ProductCode,
			&app.CategoryID, &app.Status, &app.DataCompleteness, &app.CurrentStage, &app.SubmitterID,
			&app.SubmitterName, &app.SubmittedAt, &app.CreatedAt, &app.UpdatedAt)
		if err != nil {
			return nil, err
		}
		apps = append(apps, app)
	}
	return apps, nil
}

func (r *ProductApplicationRepository) UpdateStatus(ctx context.Context, id, status, stage string) error {
	query := `UPDATE product_applications SET status=$1, current_stage=$2, updated_at=$3 WHERE id=$4`
	_, err := db.Pool.Exec(ctx, query, status, stage, time.Now(), id)
	return err
}

func (r *ProductApplicationRepository) UpdateCompleteness(ctx context.Context, id string, completeness float64) error {
	query := `UPDATE product_applications SET data_completeness=$1, updated_at=$2 WHERE id=$3`
	_, err := db.Pool.Exec(ctx, query, completeness, time.Now(), id)
	return err
}

func (r *ProductApplicationRepository) ToDTO(app *models.ProductApplication, merchantName, categoryName string) *schemas.ProductApplicationDTO {
	if app == nil {
		return nil
	}
	return &schemas.ProductApplicationDTO{
		ID:               app.ID,
		BatchID:          app.BatchID,
		MerchantID:       app.MerchantID,
		MerchantName:     merchantName,
		ProductName:      app.ProductName,
		ProductCode:      app.ProductCode,
		CategoryID:       app.CategoryID,
		CategoryName:     categoryName,
		Status:           app.Status,
		DataCompleteness: app.DataCompleteness,
		CurrentStage:     app.CurrentStage,
		SubmitterID:      app.SubmitterID,
		SubmitterName:    app.SubmitterName,
		SubmittedAt:      app.SubmittedAt,
		CreatedAt:        app.CreatedAt,
		UpdatedAt:        app.UpdatedAt,
	}
}

type SKURepository struct{}

func NewSKURepository() *SKURepository {
	return &SKURepository{}
}

func (r *SKURepository) Create(ctx context.Context, sku *models.SKU) error {
	query := `
		INSERT INTO skus (id, application_id, sku_code, sku_name, price, cost_price, market_price, stock, attributes, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := db.Pool.Exec(ctx, query,
		sku.ID, sku.ApplicationID, sku.SKUCode, sku.SKUName, sku.Price, sku.CostPrice,
		sku.MarketPrice, sku.Stock, sku.Attributes, sku.Status, sku.CreatedAt, sku.UpdatedAt)
	return err
}

func (r *SKURepository) GetByApplicationID(ctx context.Context, applicationID string) ([]models.SKU, error) {
	query := `SELECT id, application_id, sku_code, sku_name, price, cost_price, market_price, stock, attributes, status, created_at, updated_at FROM skus WHERE application_id = $1`
	rows, err := db.Pool.Query(ctx, query, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var skus []models.SKU
	for rows.Next() {
		var sku models.SKU
		err := rows.Scan(&sku.ID, &sku.ApplicationID, &sku.SKUCode, &sku.SKUName, &sku.Price,
			&sku.CostPrice, &sku.MarketPrice, &sku.Stock, &sku.Attributes, &sku.Status,
			&sku.CreatedAt, &sku.UpdatedAt)
		if err != nil {
			return nil, err
		}
		skus = append(skus, sku)
	}
	return skus, nil
}

func (r *SKURepository) ToDTO(sku *models.SKU) *schemas.SKUDTO {
	if sku == nil {
		return nil
	}
	return &schemas.SKUDTO{
		ID:             sku.ID,
		ApplicationID: sku.ApplicationID,
		SKUCode:        sku.SKUCode,
		SKUName:        sku.SKUName,
		Price:          sku.Price,
		CostPrice:      sku.CostPrice,
		MarketPrice:    sku.MarketPrice,
		Stock:          sku.Stock,
		Attributes:     sku.Attributes,
		Status:         sku.Status,
	}
}

type ProductImageRepository struct{}

func NewProductImageRepository() *ProductImageRepository {
	return &ProductImageRepository{}
}

func (r *ProductImageRepository) Create(ctx context.Context, img *models.ProductImage) error {
	query := `
		INSERT INTO product_images (id, application_id, image_type, image_url, image_name, status, reject_reason, uploaded_at, reviewed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := db.Pool.Exec(ctx, query,
		img.ID, img.ApplicationID, img.ImageType, img.ImageURL, img.ImageName,
		img.Status, img.RejectReason, img.UploadedAt, img.ReviewedAt, img.CreatedAt, img.UpdatedAt)
	return err
}

func (r *ProductImageRepository) GetByID(ctx context.Context, id string) (*models.ProductImage, error) {
	query := `SELECT id, application_id, image_type, image_url, image_name, status, reject_reason, uploaded_at, reviewed_at, created_at, updated_at FROM product_images WHERE id = $1`
	img := &models.ProductImage{}
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&img.ID, &img.ApplicationID, &img.ImageType, &img.ImageURL, &img.ImageName,
		&img.Status, &img.RejectReason, &img.UploadedAt, &img.ReviewedAt, &img.CreatedAt, &img.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return img, err
}

func (r *ProductImageRepository) GetByApplicationID(ctx context.Context, applicationID string) ([]models.ProductImage, error) {
	query := `SELECT id, application_id, image_type, image_url, image_name, status, reject_reason, uploaded_at, reviewed_at, created_at, updated_at FROM product_images WHERE application_id = $1`
	rows, err := db.Pool.Query(ctx, query, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []models.ProductImage
	for rows.Next() {
		var img models.ProductImage
		err := rows.Scan(&img.ID, &img.ApplicationID, &img.ImageType, &img.ImageURL, &img.ImageName,
			&img.Status, &img.RejectReason, &img.UploadedAt, &img.ReviewedAt, &img.CreatedAt, &img.UpdatedAt)
		if err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, nil
}

func (r *ProductImageRepository) UpdateStatus(ctx context.Context, id, status, rejectReason string) error {
	query := `UPDATE product_images SET status=$1, reject_reason=$2, reviewed_at=$3, updated_at=$4 WHERE id=$5`
	_, err := db.Pool.Exec(ctx, query, status, rejectReason, time.Now(), time.Now(), id)
	return err
}

func (r *ProductImageRepository) ToDTO(img *models.ProductImage) *schemas.ProductImageDTO {
	if img == nil {
		return nil
	}
	return &schemas.ProductImageDTO{
		ID:            img.ID,
		ApplicationID: img.ApplicationID,
		ImageType:     img.ImageType,
		ImageURL:      img.ImageURL,
		ImageName:     img.ImageName,
		Status:        img.Status,
		RejectReason:  img.RejectReason,
		UploadedAt:    img.UploadedAt,
		ReviewedAt:    img.ReviewedAt,
	}
}

type ReviewNodeRepository struct{}

func NewReviewNodeRepository() *ReviewNodeRepository {
	return &ReviewNodeRepository{}
}

func (r *ReviewNodeRepository) Create(ctx context.Context, node *models.ReviewNode) error {
	query := `
		INSERT INTO review_nodes (id, application_id, node_type, node_name, status, reviewer_id, reviewer_name, review_comment, reviewed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := db.Pool.Exec(ctx, query,
		node.ID, node.ApplicationID, node.NodeType, node.NodeName, node.Status,
		node.ReviewerID, node.ReviewerName, node.ReviewComment, node.ReviewedAt,
		node.CreatedAt, node.UpdatedAt)
	return err
}

func (r *ReviewNodeRepository) GetByApplicationID(ctx context.Context, applicationID string) ([]models.ReviewNode, error) {
	query := `SELECT id, application_id, node_type, node_name, status, reviewer_id, reviewer_name, review_comment, reviewed_at, created_at, updated_at FROM review_nodes WHERE application_id = $1 ORDER BY created_at`
	rows, err := db.Pool.Query(ctx, query, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []models.ReviewNode
	for rows.Next() {
		var node models.ReviewNode
		err := rows.Scan(&node.ID, &node.ApplicationID, &node.NodeType, &node.NodeName, &node.Status,
			&node.ReviewerID, &node.ReviewerName, &node.ReviewComment, &node.ReviewedAt,
			&node.CreatedAt, &node.UpdatedAt)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
	}
	return nodes, nil
}

func (r *ReviewNodeRepository) UpdateStatus(ctx context.Context, id, status, comment string) error {
	query := `UPDATE review_nodes SET status=$1, review_comment=$2, reviewed_at=$3, updated_at=$4 WHERE id=$5`
	_, err := db.Pool.Exec(ctx, query, status, comment, time.Now(), time.Now(), id)
	return err
}

func (r *ReviewNodeRepository) ToDTO(node *models.ReviewNode) *schemas.ReviewNodeDTO {
	if node == nil {
		return nil
	}
	return &schemas.ReviewNodeDTO{
		ID:            node.ID,
		ApplicationID: node.ApplicationID,
		NodeType:      node.NodeType,
		NodeName:      node.NodeName,
		Status:        node.Status,
		ReviewerID:    node.ReviewerID,
		ReviewerName:  node.ReviewerName,
		ReviewComment: node.ReviewComment,
		ReviewedAt:    node.ReviewedAt,
	}
}

type PriceRuleRepository struct{}

func NewPriceRuleRepository() *PriceRuleRepository {
	return &PriceRuleRepository{}
}

func (r *PriceRuleRepository) Create(ctx context.Context, rule *models.PriceRule) error {
	query := `
		INSERT INTO price_rules (id, category_id, rule_name, min_price, max_price, min_discount, max_discount, risk_level, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := db.Pool.Exec(ctx, query,
		rule.ID, rule.CategoryID, rule.RuleName, rule.MinPrice, rule.MaxPrice,
		rule.MinDiscount, rule.MaxDiscount, rule.RiskLevel, rule.Status, rule.CreatedAt, rule.UpdatedAt)
	return err
}

func (r *PriceRuleRepository) GetByCategoryID(ctx context.Context, categoryID string) ([]models.PriceRule, error) {
	query := `SELECT id, category_id, rule_name, min_price, max_price, min_discount, max_discount, risk_level, status, created_at, updated_at FROM price_rules WHERE category_id = $1 AND status = 'active'`
	rows, err := db.Pool.Query(ctx, query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []models.PriceRule
	for rows.Next() {
		var rule models.PriceRule
		err := rows.Scan(&rule.ID, &rule.CategoryID, &rule.RuleName, &rule.MinPrice, &rule.MaxPrice,
			&rule.MinDiscount, &rule.MaxDiscount, &rule.RiskLevel, &rule.Status, &rule.CreatedAt, &rule.UpdatedAt)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func (r *PriceRuleRepository) ToDTO(rule *models.PriceRule) *schemas.PriceRuleDTO {
	if rule == nil {
		return nil
	}
	return &schemas.PriceRuleDTO{
		ID:          rule.ID,
		CategoryID:  rule.CategoryID,
		RuleName:    rule.RuleName,
		MinPrice:    rule.MinPrice,
		MaxPrice:    rule.MaxPrice,
		MinDiscount: rule.MinDiscount,
		MaxDiscount: rule.MaxDiscount,
		RiskLevel:   rule.RiskLevel,
		Status:      rule.Status,
	}
}

type ListingResultRepository struct{}

func NewListingResultRepository() *ListingResultRepository {
	return &ListingResultRepository{}
}

func (r *ListingResultRepository) Create(ctx context.Context, result *models.ListingResult) error {
	query := `
		INSERT INTO listing_results (id, application_id, batch_id, merchant_id, status, listing_price, listing_time, product_url, archive_time, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := db.Pool.Exec(ctx, query,
		result.ID, result.ApplicationID, result.BatchID, result.MerchantID, result.Status,
		result.ListingPrice, result.ListingTime, result.ProductURL, result.ArchiveTime,
		result.CreatedAt, result.UpdatedAt)
	return err
}

func (r *ListingResultRepository) GetByApplicationID(ctx context.Context, applicationID string) (*models.ListingResult, error) {
	query := `SELECT id, application_id, batch_id, merchant_id, status, listing_price, listing_time, product_url, archive_time, created_at, updated_at FROM listing_results WHERE application_id = $1`
	result := &models.ListingResult{}
	err := db.Pool.QueryRow(ctx, query, applicationID).Scan(
		&result.ID, &result.ApplicationID, &result.BatchID, &result.MerchantID, &result.Status,
		&result.ListingPrice, &result.ListingTime, &result.ProductURL, &result.ArchiveTime,
		&result.CreatedAt, &result.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return result, err
}

func (r *ListingResultRepository) GetAll(ctx context.Context) ([]models.ListingResult, error) {
	query := `SELECT id, application_id, batch_id, merchant_id, status, listing_price, listing_time, product_url, archive_time, created_at, updated_at FROM listing_results ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.ListingResult
	for rows.Next() {
		var result models.ListingResult
		err := rows.Scan(&result.ID, &result.ApplicationID, &result.BatchID, &result.MerchantID, &result.Status,
			&result.ListingPrice, &result.ListingTime, &result.ProductURL, &result.ArchiveTime,
			&result.CreatedAt, &result.UpdatedAt)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}

func (r *ListingResultRepository) ToDTO(result *models.ListingResult) *schemas.ListingResultDTO {
	if result == nil {
		return nil
	}
	return &schemas.ListingResultDTO{
		ID:            result.ID,
		ApplicationID: result.ApplicationID,
		BatchID:       result.BatchID,
		MerchantID:    result.MerchantID,
		Status:        result.Status,
		ListingPrice:  result.ListingPrice,
		ListingTime:   result.ListingTime,
		ProductURL:    result.ProductURL,
		ArchiveTime:   result.ArchiveTime,
	}
}

type RejectRecordRepository struct{}

func NewRejectRecordRepository() *RejectRecordRepository {
	return &RejectRecordRepository{}
}

func (r *RejectRecordRepository) Create(ctx context.Context, record *models.RejectRecord) error {
	query := `
		INSERT INTO reject_records (id, application_id, batch_id, reject_type, reject_reason, reject_node, rejecter_id, rejecter_name, rejected_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := db.Pool.Exec(ctx, query,
		record.ID, record.ApplicationID, record.BatchID, record.RejectType, record.RejectReason,
		record.RejectNode, record.RejecterID, record.RejecterName, record.RejectedAt, record.CreatedAt)
	return err
}

func (r *RejectRecordRepository) GetByBatchID(ctx context.Context, batchID string) ([]models.RejectRecord, error) {
	query := `SELECT id, application_id, batch_id, reject_type, reject_reason, reject_node, rejecter_id, rejecter_name, rejected_at, created_at FROM reject_records WHERE batch_id = $1`
	rows, err := db.Pool.Query(ctx, query, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.RejectRecord
	for rows.Next() {
		var record models.RejectRecord
		err := rows.Scan(&record.ID, &record.ApplicationID, &record.BatchID, &record.RejectType,
			&record.RejectReason, &record.RejectNode, &record.RejecterID, &record.RejecterName,
			&record.RejectedAt, &record.CreatedAt)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

func (r *RejectRecordRepository) CountByBatchID(ctx context.Context, batchID string) (int, error) {
	query := `SELECT COUNT(*) FROM reject_records WHERE batch_id = $1`
	var count int
	err := db.Pool.QueryRow(ctx, query, batchID).Scan(&count)
	return count, err
}

func (r *RejectRecordRepository) ToDTO(record *models.RejectRecord) *schemas.RejectRecordDTO {
	if record == nil {
		return nil
	}
	return &schemas.RejectRecordDTO{
		ID:            record.ID,
		ApplicationID: record.ApplicationID,
		BatchID:       record.BatchID,
		RejectType:    record.RejectType,
		RejectReason:  record.RejectReason,
		RejectNode:    record.RejectNode,
		RejecterID:    record.RejecterID,
		RejecterName:  record.RejecterName,
		RejectedAt:    record.RejectedAt,
	}
}
