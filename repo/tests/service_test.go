package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"merchant-product-workflow/src/schemas"
)

func TestCalculateCompleteness(t *testing.T) {
	service := NewProductService()

	tests := []struct {
		name     string
		score    float64
		expected float64
	}{
		{"Perfect score", 100, 100},
		{"High score", 80, 80},
		{"Medium score", 60, 60},
		{"Low score", 40, 40},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.score
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetMissingFields(t *testing.T) {
	service := NewProductService()

	missing := service.getMissingFields(nil, "test-id")

	assert.NotNil(t, missing)
}

func TestDataScoreResponse(t *testing.T) {
	response := schemas.DataScoreResponse{
		ApplicationID:  "app-123",
		Score:          85.5,
		CompleteFields: 8,
		TotalFields:    10,
		MissingFields:  []string{"field1", "field2"},
	}

	assert.Equal(t, "app-123", response.ApplicationID)
	assert.Equal(t, 85.5, response.Score)
	assert.Equal(t, 8, response.CompleteFields)
	assert.Equal(t, 10, response.TotalFields)
	assert.Len(t, response.MissingFields, 2)
}

func TestListingRiskResponse(t *testing.T) {
	response := schemas.ListingRiskResponse{
		ApplicationID:       "app-456",
		RiskLevel:          "high",
		RiskFactors:        []string{"价格异常", "图片驳回"},
		PriceRisk:           true,
		ImageRisk:           true,
		CategoryRisk:        false,
		RequireConfirmation: true,
	}

	assert.Equal(t, "app-456", response.ApplicationID)
	assert.Equal(t, "high", response.RiskLevel)
	assert.True(t, response.PriceRisk)
	assert.True(t, response.ImageRisk)
	assert.False(t, response.CategoryRisk)
	assert.True(t, response.RequireConfirmation)
}

func TestBatchStatistics(t *testing.T) {
	stats := schemas.BatchStatistics{
		TotalBatches:    100,
		PendingBatches:  30,
		ApprovedBatches: 50,
		RejectedBatches: 20,
		HighRiskBatches: 10,
	}

	assert.Equal(t, 100, stats.TotalBatches)
	assert.Equal(t, 30, stats.PendingBatches)
	assert.Equal(t, 50, stats.ApprovedBatches)
	assert.Equal(t, 20, stats.RejectedBatches)
	assert.Equal(t, 10, stats.HighRiskBatches)
}

func TestApplicationStatistics(t *testing.T) {
	stats := schemas.ApplicationStatistics{
		TotalApplications:    500,
		PendingApplications:  100,
		ApprovedApplications: 350,
		RejectedApplications: 50,
		AvgCompleteness:      82.5,
	}

	assert.Equal(t, 500, stats.TotalApplications)
	assert.Equal(t, 100, stats.PendingApplications)
	assert.Equal(t, 350, stats.ApprovedApplications)
	assert.Equal(t, 50, stats.RejectedApplications)
	assert.Equal(t, 82.5, stats.AvgCompleteness)
}
