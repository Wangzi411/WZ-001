package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"merchant-product-workflow/src/models"
	"merchant-product-workflow/src/repositories"
	"merchant-product-workflow/src/schemas"
)

type ProductService struct {
	merchantRepo    *repositories.MerchantRepository
	categoryRepo    *repositories.CategoryTemplateRepository
	batchRepo       *repositories.BatchRepository
	applicationRepo *repositories.ProductApplicationRepository
	skuRepo         *repositories.SKURepository
	imageRepo       *repositories.ProductImageRepository
	reviewNodeRepo  *repositories.ReviewNodeRepository
	priceRuleRepo   *repositories.PriceRuleRepository
	listingRepo     *repositories.ListingResultRepository
	rejectRepo      *repositories.RejectRecordRepository
}

func NewProductService() *ProductService {
	return &ProductService{
		merchantRepo:    repositories.NewMerchantRepository(),
		categoryRepo:    repositories.NewCategoryTemplateRepository(),
		batchRepo:       repositories.NewBatchRepository(),
		applicationRepo: repositories.NewProductApplicationRepository(),
		skuRepo:         repositories.NewSKURepository(),
		imageRepo:       repositories.NewProductImageRepository(),
		reviewNodeRepo:  repositories.NewReviewNodeRepository(),
		priceRuleRepo:   repositories.NewPriceRuleRepository(),
		listingRepo:     repositories.NewListingResultRepository(),
		rejectRepo:      repositories.NewRejectRecordRepository(),
	}
}

func (s *ProductService) CreateApplication(ctx context.Context, req *schemas.CreateApplicationRequest) (*schemas.ProductApplicationDTO, error) {
	now := time.Now()
	applicationID := uuid.New().String()

	merchant, err := s.merchantRepo.GetByID(ctx, req.MerchantID)
	if err != nil || merchant == nil {
		return nil, fmt.Errorf("merchant not found")
	}

	category, err := s.categoryRepo.GetByID(ctx, req.CategoryID)
	if err != nil || category == nil {
		return nil, fmt.Errorf("category not found")
	}

	app := &models.ProductApplication{
		ID:              applicationID,
		BatchID:         req.MerchantID,
		MerchantID:      req.MerchantID,
		ProductName:     req.ProductName,
		ProductCode:     req.ProductCode,
		CategoryID:      req.CategoryID,
		Status:          "draft",
		DataCompleteness: 0,
		CurrentStage:    "submit",
		SubmitterID:     req.SubmitterID,
		SubmitterName:   req.SubmitterName,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.applicationRepo.Create(ctx, app); err != nil {
		return nil, err
	}

	for _, skuReq := range req.SKUs {
		sku := &models.SKU{
			ID:             uuid.New().String(),
			ApplicationID:  applicationID,
			SKUCode:        skuReq.SKUCode,
			SKUName:        skuReq.SKUName,
			Price:          skuReq.Price,
			CostPrice:      skuReq.CostPrice,
			MarketPrice:    skuReq.MarketPrice,
			Stock:          skuReq.Stock,
			Attributes:     skuReq.Attributes,
			Status:         "active",
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := s.skuRepo.Create(ctx, sku); err != nil {
			return nil, err
		}
	}

	for _, imgReq := range req.Images {
		img := &models.ProductImage{
			ID:            uuid.New().String(),
			ApplicationID: applicationID,
			ImageType:     imgReq.ImageType,
			ImageURL:      imgReq.ImageURL,
			ImageName:     imgReq.ImageName,
			Status:        "pending",
			UploadedAt:    now,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if err := s.imageRepo.Create(ctx, img); err != nil {
			return nil, err
		}
	}

	reviewNodes := []struct {
		NodeType string
		NodeName string
	}{
		{"category_review", "类目属性复核"},
		{"image_review", "主图素材复核"},
		{"price_review", "价格风险评估"},
		{"operation_confirm", "运营确认"},
	}

	for _, node := range reviewNodes {
		reviewNode := &models.ReviewNode{
			ID:            uuid.New().String(),
			ApplicationID: applicationID,
			NodeType:      node.NodeType,
			NodeName:      node.NodeName,
			Status:        "pending",
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if err := s.reviewNodeRepo.Create(ctx, reviewNode); err != nil {
			return nil, err
		}
	}

	completeness := s.calculateCompleteness(ctx, applicationID)
	s.applicationRepo.UpdateCompleteness(ctx, applicationID, completeness)

	return s.applicationRepo.ToDTO(app, merchant.Name, category.Name), nil
}

func (s *ProductService) calculateCompleteness(ctx context.Context, applicationID string) float64 {
	score := 0.0
	totalFields := 10

	app, err := s.applicationRepo.GetByID(ctx, applicationID)
	if err != nil || app == nil {
		return 0
	}

	if app.ProductName != "" {
		score += 1
	}
	if app.ProductCode != "" {
		score += 1
	}
	if app.CategoryID != "" {
		score += 1
	}
	if app.SubmitterID != "" {
		score += 1
	}

	skus, _ := s.skuRepo.GetByApplicationID(ctx, applicationID)
	if len(skus) > 0 {
		score += 2
		for _, sku := range skus {
			if sku.Price > 0 {
				score += 0.5
			}
			if sku.SKUCode != "" {
				score += 0.5
			}
		}
	}

	images, _ := s.imageRepo.GetByApplicationID(ctx, applicationID)
	if len(images) >= 5 {
		score += 2
	} else if len(images) > 0 {
		score += float64(len(images)) * 0.4
	}

	return (score / float64(totalFields)) * 100
}

func (s *ProductService) GetDataScore(ctx context.Context, applicationID string) (*schemas.DataScoreResponse, error) {
	app, err := s.applicationRepo.GetByID(ctx, applicationID)
	if err != nil || app == nil {
		return nil, fmt.Errorf("application not found")
	}

	score := s.calculateCompleteness(ctx, applicationID)
	missingFields := s.getMissingFields(ctx, applicationID)

	return &schemas.DataScoreResponse{
		ApplicationID:  applicationID,
		Score:          score,
		CompleteFields: 10 - len(missingFields),
		TotalFields:    10,
		MissingFields:  missingFields,
	}, nil
}

func (s *ProductService) getMissingFields(ctx context.Context, applicationID string) []string {
	var missing []string
	app, _ := s.applicationRepo.GetByID(ctx, applicationID)

	if app.ProductName == "" {
		missing = append(missing, "product_name")
	}
	if app.ProductCode == "" {
		missing = append(missing, "product_code")
	}
	if app.CategoryID == "" {
		missing = append(missing, "category_id")
	}

	skus, _ := s.skuRepo.GetByApplicationID(ctx, applicationID)
	if len(skus) == 0 {
		missing = append(missing, "skus")
	}

	images, _ := s.imageRepo.GetByApplicationID(ctx, applicationID)
	if len(images) < 5 {
		missing = append(missing, "product_images (需要至少5张)")
	}

	return missing
}

func (s *ProductService) GetListingRisk(ctx context.Context, applicationID string) (*schemas.ListingRiskResponse, error) {
	app, err := s.applicationRepo.GetByID(ctx, applicationID)
	if err != nil || app == nil {
		return nil, fmt.Errorf("application not found")
	}

	response := &schemas.ListingRiskResponse{
		ApplicationID: applicationID,
		RiskLevel:     "normal",
		RiskFactors:   []string{},
	}

	skus, _ := s.skuRepo.GetByApplicationID(ctx, applicationID)
	if len(skus) > 0 {
		rules, _ := s.priceRuleRepo.GetByCategoryID(ctx, app.CategoryID)
		for _, sku := range skus {
			for _, rule := range rules {
				if rule.MinPrice > 0 && sku.Price < rule.MinPrice {
					response.PriceRisk = true
					response.RiskFactors = append(response.RiskFactors, fmt.Sprintf("价格低于类目最低限价: %.2f", rule.MinPrice))
				}
				if rule.MaxPrice > 0 && sku.Price > rule.MaxPrice {
					response.PriceRisk = true
					response.RiskFactors = append(response.RiskFactors, fmt.Sprintf("价格高于类目最高限价: %.2f", rule.MaxPrice))
				}
				if rule.MinDiscount > 0 && sku.MarketPrice > 0 {
					discount := (sku.MarketPrice - sku.Price) / sku.MarketPrice * 100
					if discount < rule.MinDiscount {
						response.PriceRisk = true
						response.RiskFactors = append(response.RiskFactors, fmt.Sprintf("折扣低于类目最低折扣: %.2f%%", rule.MinDiscount))
					}
				}
			}
		}
	}

	images, _ := s.imageRepo.GetByApplicationID(ctx, applicationID)
	pendingImages := 0
	rejectedImages := 0
	for _, img := range images {
		if img.Status == "pending" {
			pendingImages++
		}
		if img.Status == "rejected" {
			rejectedImages++
		}
	}
	if pendingImages > 0 {
		response.ImageRisk = true
		response.RiskFactors = append(response.RiskFactors, fmt.Sprintf("有 %d 张图片待审核", pendingImages))
	}
	if rejectedImages > 0 {
		response.ImageRisk = true
		response.RiskFactors = append(response.RiskFactors, fmt.Sprintf("有 %d 张图片被驳回", rejectedImages))
		response.RequireConfirmation = true
	}

	if response.PriceRisk || response.ImageRisk {
		response.RiskLevel = "medium"
	}

	if response.RequireConfirmation {
		response.RiskLevel = "high"
	}

	return response, nil
}

func (s *ProductService) SubmitApplication(ctx context.Context, id string) error {
	app, err := s.applicationRepo.GetByID(ctx, id)
	if err != nil || app == nil {
		return fmt.Errorf("application not found")
	}

	completeness := s.calculateCompleteness(ctx, id)
	if completeness < 80 {
		return fmt.Errorf("资料完整度低于80%%，不能提交。当前完整度: %.2f%%", completeness)
	}

	now := time.Now()
	app.Status = "submitted"
	app.CurrentStage = "category_review"
	app.DataCompleteness = completeness
	app.SubmittedAt = &now

	return s.applicationRepo.UpdateStatus(ctx, id, "submitted", "category_review")
}

func (s *ProductService) ReviewCategory(ctx context.Context, req *schemas.ReviewRequest) error {
	app, err := s.applicationRepo.GetByID(ctx, req.ApplicationID)
	if err != nil || app == nil {
		return fmt.Errorf("application not found")
	}

	if req.Status == "approved" {
		s.applicationRepo.UpdateStatus(ctx, req.ApplicationID, "submitted", "image_review")
	} else if req.Status == "rejected" {
		s.applicationRepo.UpdateStatus(ctx, req.ApplicationID, "rejected", "category_review")
		s.createRejectRecord(ctx, req.ApplicationID, app.BatchID, "category", req.ReviewComment, req.ReviewerName)
	}

	nodes, _ := s.reviewNodeRepo.GetByApplicationID(ctx, req.ApplicationID)
	for _, node := range nodes {
		if node.NodeType == "category_review" {
			s.reviewNodeRepo.UpdateStatus(ctx, node.ID, req.Status, req.ReviewComment)
			break
		}
	}

	return nil
}

func (s *ProductService) ReviewImage(ctx context.Context, req *schemas.ImageReviewRequest) error {
	app, err := s.applicationRepo.GetByID(ctx, req.ApplicationID)
	if err != nil || app == nil {
		return fmt.Errorf("application not found")
	}

	s.imageRepo.UpdateStatus(ctx, req.ID, req.Status, req.RejectReason)

	if req.Status == "rejected" {
		s.createRejectRecord(ctx, req.ApplicationID, app.BatchID, "image", req.RejectReason, req.ReviewerName)
	}

	images, _ := s.imageRepo.GetByApplicationID(ctx, req.ApplicationID)
	allReviewed := true
	hasRejected := false
	for _, img := range images {
		if img.Status == "pending" {
			allReviewed = false
		}
		if img.Status == "rejected" {
			hasRejected = true
		}
	}

	if allReviewed && !hasRejected {
		s.applicationRepo.UpdateStatus(ctx, req.ApplicationID, "submitted", "price_review")
	} else if hasRejected {
		s.applicationRepo.UpdateStatus(ctx, req.ApplicationID, "pending", "image_review")
	}

	nodes, _ := s.reviewNodeRepo.GetByApplicationID(ctx, req.ApplicationID)
	for _, node := range nodes {
		if node.NodeType == "image_review" {
			s.reviewNodeRepo.UpdateStatus(ctx, node.ID, req.Status, req.RejectReason)
			break
		}
	}

	return nil
}

func (s *ProductService) ReviewPrice(ctx context.Context, req *schemas.ReviewRequest) error {
	app, err := s.applicationRepo.GetByID(ctx, req.ApplicationID)
	if err != nil || app == nil {
		return fmt.Errorf("application not found")
	}

	risk, _ := s.GetListingRisk(ctx, req.ApplicationID)
	if risk.RequireConfirmation && req.Status == "approved" {
		return fmt.Errorf("价格异常需要类目运营确认")
	}

	if req.Status == "approved" {
		s.applicationRepo.UpdateStatus(ctx, req.ApplicationID, "submitted", "operation_confirm")
	} else if req.Status == "rejected" {
		s.applicationRepo.UpdateStatus(ctx, req.ApplicationID, "rejected", "price_review")
		s.createRejectRecord(ctx, req.ApplicationID, app.BatchID, "price", req.ReviewComment, req.ReviewerName)
	}

	nodes, _ := s.reviewNodeRepo.GetByApplicationID(ctx, req.ApplicationID)
	for _, node := range nodes {
		if node.NodeType == "price_review" {
			s.reviewNodeRepo.UpdateStatus(ctx, node.ID, req.Status, req.ReviewComment)
			break
		}
	}

	return nil
}

func (s *ProductService) OperationConfirm(ctx context.Context, req *schemas.ReviewRequest) error {
	app, err := s.applicationRepo.GetByID(ctx, req.ApplicationID)
	if err != nil || app == nil {
		return fmt.Errorf("application not found")
	}

	completeness := s.calculateCompleteness(ctx, req.ApplicationID)
	if completeness < 80 {
		return fmt.Errorf("资料完整度低于80%%，不能进入运营确认")
	}

	if req.Status == "approved" {
		s.applicationRepo.UpdateStatus(ctx, req.ApplicationID, "approved", "completed")
		s.createListingResult(ctx, req.ApplicationID, app.BatchID, app.MerchantID)
		s.updateBatchStats(ctx, app.BatchID)
	} else if req.Status == "rejected" {
		s.applicationRepo.UpdateStatus(ctx, req.ApplicationID, "rejected", "operation_confirm")
		s.createRejectRecord(ctx, req.ApplicationID, app.BatchID, "operation", req.ReviewComment, req.ReviewerName)
		s.updateBatchStats(ctx, app.BatchID)
	}

	nodes, _ := s.reviewNodeRepo.GetByApplicationID(ctx, req.ApplicationID)
	for _, node := range nodes {
		if node.NodeType == "operation_confirm" {
			s.reviewNodeRepo.UpdateStatus(ctx, node.ID, req.Status, req.ReviewComment)
			break
		}
	}

	return nil
}

func (s *ProductService) createRejectRecord(ctx context.Context, applicationID, batchID, rejectType, rejectReason, rejecterName string) {
	record := &models.RejectRecord{
		ID:            uuid.New().String(),
		ApplicationID: applicationID,
		BatchID:       batchID,
		RejectType:    rejectType,
		RejectReason:  rejectReason,
		RejectNode:    rejectType,
		RejecterID:    "",
		RejecterName:  rejecterName,
		RejectedAt:    time.Now(),
		CreatedAt:     time.Now(),
	}
	s.rejectRepo.Create(ctx, record)
}

func (s *ProductService) createListingResult(ctx context.Context, applicationID, batchID, merchantID string) {
	result := &models.ListingResult{
		ID:            uuid.New().String(),
		ApplicationID: applicationID,
		BatchID:       batchID,
		MerchantID:    merchantID,
		Status:        "listed",
		ListingTime:   &time.Time{},
		ProductURL:    fmt.Sprintf("https://example.com/product/%s", applicationID),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	t := time.Now()
	result.ListingTime = &t
	s.listingRepo.Create(ctx, result)
}

func (s *ProductService) updateBatchStats(ctx context.Context, batchID string) {
	batch, _ := s.batchRepo.GetByID(ctx, batchID)
	if batch == nil {
		return
	}

	apps, _ := s.applicationRepo.GetByBatchID(ctx, batchID)
	approved := 0
	rejected := 0
	pending := 0

	for _, app := range apps {
		if app.Status == "approved" {
			approved++
		} else if app.Status == "rejected" {
			rejected++
		} else {
			pending++
		}
	}

	batch.TotalCount = len(apps)
	batch.ApprovedCount = approved
	batch.RejectedCount = rejected
	batch.PendingCount = pending

	if batch.TotalCount > 0 {
		rejectRatio := float64(batch.RejectedCount) / float64(batch.TotalCount)
		if rejectRatio > 0.5 {
			batch.RiskLevel = "high"
		} else if rejectRatio > 0.3 {
			batch.RiskLevel = "medium"
		} else {
			batch.RiskLevel = "normal"
		}
	}

	if approved == batch.TotalCount && batch.TotalCount > 0 {
		batch.Status = "completed"
	}

	s.batchRepo.Update(ctx, batch)
}

func (s *ProductService) GetApplications(ctx context.Context) ([]schemas.ProductApplicationDTO, error) {
	apps, err := s.applicationRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var result []schemas.ProductApplicationDTO
	for _, app := range apps {
		merchant, _ := s.merchantRepo.GetByID(ctx, app.MerchantID)
		category, _ := s.categoryRepo.GetByID(ctx, app.CategoryID)

		merchantName := ""
		if merchant != nil {
			merchantName = merchant.Name
		}
		categoryName := ""
		if category != nil {
			categoryName = category.Name
		}

		result = append(result, *s.applicationRepo.ToDTO(&app, merchantName, categoryName))
	}

	return result, nil
}

func (s *ProductService) GetApplicationByID(ctx context.Context, id string) (*schemas.ProductApplicationDTO, error) {
	app, err := s.applicationRepo.GetByID(ctx, id)
	if err != nil || app == nil {
		return nil, fmt.Errorf("application not found")
	}

	merchant, _ := s.merchantRepo.GetByID(ctx, app.MerchantID)
	category, _ := s.categoryRepo.GetByID(ctx, app.CategoryID)

	merchantName := ""
	if merchant != nil {
		merchantName = merchant.Name
	}
	categoryName := ""
	if category != nil {
		categoryName = category.Name
	}

	return s.applicationRepo.ToDTO(app, merchantName, categoryName), nil
}

func (s *ProductService) GetSKUsByApplicationID(ctx context.Context, applicationID string) ([]schemas.SKUDTO, error) {
	skus, err := s.skuRepo.GetByApplicationID(ctx, applicationID)
	if err != nil {
		return nil, err
	}

	var result []schemas.SKUDTO
	for _, sku := range skus {
		result = append(result, *s.skuRepo.ToDTO(&sku))
	}

	return result, nil
}

func (s *ProductService) GetImagesByApplicationID(ctx context.Context, applicationID string) ([]schemas.ProductImageDTO, error) {
	images, err := s.imageRepo.GetByApplicationID(ctx, applicationID)
	if err != nil {
		return nil, err
	}

	var result []schemas.ProductImageDTO
	for _, img := range images {
		result = append(result, *s.imageRepo.ToDTO(&img))
	}

	return result, nil
}

func (s *ProductService) GetReviewNodesByApplicationID(ctx context.Context, applicationID string) ([]schemas.ReviewNodeDTO, error) {
	nodes, err := s.reviewNodeRepo.GetByApplicationID(ctx, applicationID)
	if err != nil {
		return nil, err
	}

	var result []schemas.ReviewNodeDTO
	for _, node := range nodes {
		result = append(result, *s.reviewNodeRepo.ToDTO(&node))
	}

	return result, nil
}

func (s *ProductService) GetBatches(ctx context.Context) ([]schemas.BatchDTO, error) {
	batches, err := s.batchRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var result []schemas.BatchDTO
	for _, batch := range batches {
		merchant, _ := s.merchantRepo.GetByID(ctx, batch.MerchantID)
		merchantName := ""
		if merchant != nil {
			merchantName = merchant.Name
		}
		result = append(result, *s.batchRepo.ToDTO(&batch, merchantName))
	}

	return result, nil
}

func (s *ProductService) GetBatchByID(ctx context.Context, id string) (*schemas.BatchDTO, error) {
	batch, err := s.batchRepo.GetByID(ctx, id)
	if err != nil || batch == nil {
		return nil, fmt.Errorf("batch not found")
	}

	merchant, _ := s.merchantRepo.GetByID(ctx, batch.MerchantID)
	merchantName := ""
	if merchant != nil {
		merchantName = merchant.Name
	}

	return s.batchRepo.ToDTO(batch, merchantName), nil
}

func (s *ProductService) GetMerchants(ctx context.Context) ([]schemas.MerchantDTO, error) {
	merchants, err := s.merchantRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var result []schemas.MerchantDTO
	for _, m := range merchants {
		result = append(result, *s.merchantRepo.ToDTO(&m))
	}

	return result, nil
}

func (s *ProductService) GetCategories(ctx context.Context) ([]schemas.CategoryTemplateDTO, error) {
	categories, err := s.categoryRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var result []schemas.CategoryTemplateDTO
	for _, c := range categories {
		result = append(result, *s.categoryRepo.ToDTO(&c))
	}

	return result, nil
}

func (s *ProductService) GetListingResults(ctx context.Context) ([]schemas.ListingResultDTO, error) {
	results, err := s.listingRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var result []schemas.ListingResultDTO
	for _, r := range results {
		result = append(result, *s.listingRepo.ToDTO(&r))
	}

	return result, nil
}

func (s *ProductService) GetBatchStatistics(ctx context.Context) (*schemas.BatchStatistics, error) {
	batches, err := s.batchRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	stats := &schemas.BatchStatistics{
		TotalBatches:    len(batches),
		PendingBatches:  0,
		ApprovedBatches: 0,
		RejectedBatches: 0,
		HighRiskBatches: 0,
	}

	for _, b := range batches {
		switch b.Status {
		case "pending":
			stats.PendingBatches++
		case "completed":
			stats.ApprovedBatches++
		case "rejected":
			stats.RejectedBatches++
		}
		if b.RiskLevel == "high" {
			stats.HighRiskBatches++
		}
	}

	return stats, nil
}

func (s *ProductService) GetApplicationStatistics(ctx context.Context) (*schemas.ApplicationStatistics, error) {
	apps, err := s.applicationRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	stats := &schemas.ApplicationStatistics{
		TotalApplications:   len(apps),
		PendingApplications: 0,
		ApprovedApplications: 0,
		RejectedApplications: 0,
		AvgCompleteness:      0,
	}

	totalCompleteness := 0.0
	for _, app := range apps {
		switch app.Status {
		case "draft", "submitted":
			stats.PendingApplications++
		case "approved":
			stats.ApprovedApplications++
		case "rejected":
			stats.RejectedApplications++
		}
		totalCompleteness += app.DataCompleteness
	}

	if len(apps) > 0 {
		stats.AvgCompleteness = totalCompleteness / float64(len(apps))
	}

	return stats, nil
}

type jsonMap map[string]interface{}

func (s *ProductService) GetRejectRecordsByBatchID(ctx context.Context, batchID string) ([]schemas.RejectRecordDTO, error) {
	records, err := s.rejectRepo.GetByBatchID(ctx, batchID)
	if err != nil {
		return nil, err
	}

	var result []schemas.RejectRecordDTO
	for _, r := range records {
		result = append(result, *s.rejectRepo.ToDTO(&r))
	}

	return result, nil
}
