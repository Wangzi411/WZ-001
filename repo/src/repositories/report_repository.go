package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"merchant-product-workflow/src/db"
	"merchant-product-workflow/src/models"
)

type ReportRepository struct {
	pool *pgxpool.Pool
}

func NewReportRepository() *ReportRepository {
	return &ReportRepository{pool: db.Pool}
}

func (r *ReportRepository) GetDailyApplications(ctx context.Context, date time.Time) ([]models.ProductApplication, error) {
	query := `
		SELECT id, batch_id, merchant_id, product_name, product_code, category_id, status, 
		       data_completeness, current_stage, submitter_id, submitter_name, submitted_at, created_at, updated_at 
		FROM product_applications 
		WHERE DATE(created_at) = $1
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, date)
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

func (r *ReportRepository) GetApplicationsByStatus(ctx context.Context) (map[string]int, error) {
	query := `
		SELECT status, COUNT(*) as count 
		FROM product_applications 
		GROUP BY status
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		result[status] = count
	}
	return result, nil
}

func (r *ReportRepository) GetApplicationsByStage(ctx context.Context) (map[string]int, error) {
	query := `
		SELECT current_stage, COUNT(*) as count 
		FROM product_applications 
		GROUP BY current_stage
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var stage string
		var count int
		if err := rows.Scan(&stage, &count); err != nil {
			return nil, err
		}
		result[stage] = count
	}
	return result, nil
}

func (r *ReportRepository) GetBatchesByRiskLevel(ctx context.Context) (map[string]int, error) {
	query := `
		SELECT risk_level, COUNT(*) as count 
		FROM batches 
		GROUP BY risk_level
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var riskLevel string
		var count int
		if err := rows.Scan(&riskLevel, &count); err != nil {
			return nil, err
		}
		result[riskLevel] = count
	}
	return result, nil
}

func (r *ReportRepository) GetAverageCompleteness(ctx context.Context) (float64, error) {
	query := `SELECT AVG(data_completeness) FROM product_applications`
	var avg float64
	err := r.pool.QueryRow(ctx, query).Scan(&avg)
	return avg, err
}

func (r *ReportRepository) GetTopMerchants(ctx context.Context, limit int) ([]struct {
	MerchantID string
	Count       int
}, error) {
	query := `
		SELECT merchant_id, COUNT(*) as count 
		FROM product_applications 
		GROUP BY merchant_id 
		ORDER BY count DESC 
		LIMIT $1
	`
	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []struct {
		MerchantID string
		Count      int
	}
	for rows.Next() {
		var item struct {
			MerchantID string
			Count      int
		}
		if err := rows.Scan(&item.MerchantID, &item.Count); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

func (r *ReportRepository) GetTopCategories(ctx context.Context, limit int) ([]struct {
	CategoryID string
	Count      int
}, error) {
	query := `
		SELECT category_id, COUNT(*) as count 
		FROM product_applications 
		GROUP BY category_id 
		ORDER BY count DESC 
		LIMIT $1
	`
	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []struct {
		CategoryID string
		Count      int
	}
	for rows.Next() {
		var item struct {
			CategoryID string
			Count      int
		}
		if err := rows.Scan(&item.CategoryID, &item.Count); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

func (r *ReportRepository) GetRejectionRate(ctx context.Context) (float64, error) {
	query := `
		SELECT 
			CAST(COUNT(CASE WHEN status = 'rejected' THEN 1 END) AS FLOAT) / 
			CAST(COUNT(*) AS FLOAT) * 100 
		FROM product_applications
	`
	var rate float64
	err := r.pool.QueryRow(ctx, query).Scan(&rate)
	if err != nil {
		return 0, err
	}
	return rate, nil
}

func (r *ReportRepository) GetApprovalRate(ctx context.Context) (float64, error) {
	query := `
		SELECT 
			CAST(COUNT(CASE WHEN status = 'approved' THEN 1 END) AS FLOAT) / 
			CAST(COUNT(*) AS FLOAT) * 100 
		FROM product_applications
	`
	var rate float64
	err := r.pool.QueryRow(ctx, query).Scan(&rate)
	if err != nil {
		return 0, err
	}
	return rate, nil
}

func (r *ReportRepository) GetAverageReviewTime(ctx context.Context) (time.Duration, error) {
	query := `
		SELECT AVG(EXTRACT(EPOCH FROM (reviewed_at - created_at)))
		FROM review_nodes 
		WHERE reviewed_at IS NOT NULL
	`
	var avgSeconds float64
	err := r.pool.QueryRow(ctx, query).Scan(&avgSeconds)
	if err != nil {
		return 0, err
	}
	return time.Duration(avgSeconds) * time.Second, nil
}

func (r *ReportRepository) GenerateDailyReport(ctx context.Context, date time.Time) (map[string]interface{}, error) {
	apps, err := r.GetDailyApplications(ctx, date)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily applications: %w", err)
	}

	statusCounts, err := r.GetApplicationsByStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get status counts: %w", err)
	}

	avgCompleteness, err := r.GetAverageCompleteness(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get average completeness: %w", err)
	}

	rejectionRate, err := r.GetRejectionRate(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get rejection rate: %w", err)
	}

	return map[string]interface{}{
		"date":             date,
		"total_applications": len(apps),
		"status_breakdown": statusCounts,
		"avg_completeness": avgCompleteness,
		"rejection_rate":   rejectionRate,
	}, nil
}
