package services

import (
	"context"
	"time"

	"merchant-product-workflow/src/repositories"
)

type ReportService struct {
	reportRepo *repositories.ReportRepository
}

func NewReportService() *ReportService {
	return &ReportService{
		reportRepo: repositories.NewReportRepository(),
	}
}

func (s *ReportService) GetDailyReport(ctx context.Context) (map[string]interface{}, error) {
	return s.reportRepo.GenerateDailyReport(ctx, time.Now())
}

func (s *ReportService) GetStatusReport(ctx context.Context) (map[string]int, error) {
	return s.reportRepo.GetApplicationsByStatus(ctx)
}

func (s *ReportService) GetStageReport(ctx context.Context) (map[string]int, error) {
	return s.reportRepo.GetApplicationsByStage(ctx)
}

func (s *ReportService) GetRiskReport(ctx context.Context) (map[string]int, error) {
	return s.reportRepo.GetBatchesByRiskLevel(ctx)
}

func (s *ReportService) GetCompletenessReport(ctx context.Context) (float64, error) {
	return s.reportRepo.GetAverageCompleteness(ctx)
}

func (s *ReportService) GetRejectionRateReport(ctx context.Context) (float64, error) {
	return s.reportRepo.GetRejectionRate(ctx)
}

func (s *ReportService) GetApprovalRateReport(ctx context.Context) (float64, error) {
	return s.reportRepo.GetApprovalRate(ctx)
}

func (s *ReportService) GetTopMerchants(ctx context.Context, limit int) ([]struct {
	MerchantID string
	Count       int
}, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.reportRepo.GetTopMerchants(ctx, limit)
}

func (s *ReportService) GetTopCategories(ctx context.Context, limit int) ([]struct {
	CategoryID string
	Count      int
}, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.reportRepo.GetTopCategories(ctx, limit)
}

func (s *ReportService) GetAverageReviewTime(ctx context.Context) (string, error) {
	duration, err := s.reportRepo.GetAverageReviewTime(ctx)
	if err != nil {
		return "", err
	}
	return duration.String(), nil
}

func (s *ReportService) GetDashboardSummary(ctx context.Context) (map[string]interface{}, error) {
	statusReport, err := s.GetStatusReport(ctx)
	if err != nil {
		return nil, err
	}

	stageReport, err := s.GetStageReport(ctx)
	if err != nil {
		return nil, err
	}

	riskReport, err := s.GetRiskReport(ctx)
	if err != nil {
		return nil, err
	}

	completeness, err := s.GetCompletenessReport(ctx)
	if err != nil {
		return nil, err
	}

	rejectionRate, err := s.GetRejectionRateReport(ctx)
	if err != nil {
		return nil, err
	}

	approvalRate, err := s.GetApprovalRateReport(ctx)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"status_report":    statusReport,
		"stage_report":    stageReport,
		"risk_report":     riskReport,
		"avg_completeness": completeness,
		"rejection_rate":   rejectionRate,
		"approval_rate":   approvalRate,
	}, nil
}
