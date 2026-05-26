package services

import (
	"context"
	"merchant-product-workflow/src/db"
	"merchant-product-workflow/src/models"
	"time"

	"github.com/google/uuid"
)

type AuditService struct{}

func NewAuditService() *AuditService {
	return &AuditService{}
}

func (s *AuditService) LogAction(ctx context.Context, userID, action, entityType, entityID, details, ipAddress, userAgent string) error {
	log := models.AuditLog{
		ID:         uuid.New().String(),
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
		IPAddress:  ipAddress,
		UserAgent:  userAgent,
		CreatedAt:  time.Now(),
	}

	query := `INSERT INTO audit_logs (id, user_id, action, entity_type, entity_id, details, ip_address, user_agent, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := db.Pool.Exec(ctx, query, log.ID, log.UserID, log.Action, log.EntityType, log.EntityID, log.Details, log.IPAddress, log.UserAgent, log.CreatedAt)
	return err
}

func (s *AuditService) GetEntityHistory(ctx context.Context, entityType, entityID string) ([]models.AuditLog, error) {
	query := `SELECT id, user_id, action, entity_type, entity_id, details, ip_address, user_agent, created_at FROM audit_logs WHERE entity_type = $1 AND entity_id = $2 ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		err := rows.Scan(&log.ID, &log.UserID, &log.Action, &log.EntityType, &log.EntityID, &log.Details, &log.IPAddress, &log.UserAgent, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (s *AuditService) GetUserActions(ctx context.Context, userID string, limit int) ([]models.AuditLog, error) {
	query := `SELECT id, user_id, action, entity_type, entity_id, details, ip_address, user_agent, created_at FROM audit_logs WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`
	rows, err := db.Pool.Query(ctx, query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		err := rows.Scan(&log.ID, &log.UserID, &log.Action, &log.EntityType, &log.EntityID, &log.Details, &log.IPAddress, &log.UserAgent, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}
