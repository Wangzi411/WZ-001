package services

import (
	"context"
	"merchant-product-workflow/src/db"
	"merchant-product-workflow/src/models"
	"merchant-product-workflow/src/schemas"
	"time"

	"github.com/google/uuid"
)

type NotificationService struct{}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

func (s *NotificationService) NotifyApplicationSubmitted(ctx context.Context, app *models.ProductApplication) error {
	notification := models.Notification{
		ID:            uuid.New().String(),
		UserID:        app.SubmitterID,
		Type:          "application_submitted",
		Title:         "上新申请已提交",
		Content:       "您提交的商品上新申请已成功提交，等待审核",
		RelatedID:     app.ID,
		RelatedType:   "application",
		Status:        "unread",
		Priority:      "normal",
		ScheduledAt:   time.Now(),
		SentAt:        time.Now(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	query := `INSERT INTO notifications (id, user_id, type, title, content, related_id, related_type, status, priority, scheduled_at, sent_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`
	_, err := db.Pool.Exec(ctx, query, notification.ID, notification.UserID, notification.Type, notification.Title, notification.Content, notification.RelatedID, notification.RelatedType, notification.Status, notification.Priority, notification.ScheduledAt, notification.SentAt, notification.CreatedAt, notification.UpdatedAt)
	return err
}

func (s *NotificationService) NotifyReviewCompleted(ctx context.Context, app *models.ProductApplication, reviewerName string, status string) error {
	title := "审核完成"
	content := ""
	if status == "approved" {
		content = "您的商品上新申请已通过审核"
	} else {
		content = "您的商品上新申请已被驳回"
	}

	notification := models.Notification{
		ID:            uuid.New().String(),
		UserID:        app.SubmitterID,
		Type:          "review_completed",
		Title:         title,
		Content:       content,
		RelatedID:     app.ID,
		RelatedType:   "application",
		Status:        "unread",
		Priority:      "high",
		ScheduledAt:   time.Now(),
		SentAt:        time.Now(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	query := `INSERT INTO notifications (id, user_id, type, title, content, related_id, related_type, status, priority, scheduled_at, sent_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`
	_, err := db.Pool.Exec(ctx, query, notification.ID, notification.UserID, notification.Type, notification.Title, notification.Content, notification.RelatedID, notification.RelatedType, notification.Status, notification.Priority, notification.ScheduledAt, notification.SentAt, notification.CreatedAt, notification.UpdatedAt)
	return err
}

func (s *NotificationService) NotifyBatchRiskAlert(ctx context.Context, batch *models.Batch) error {
	if batch.RiskLevel != "high" {
		return nil
	}

	notification := models.Notification{
		ID:            uuid.New().String(),
		UserID:        "admin",
		Type:          "batch_risk_alert",
		Title:         "批次风险预警",
		Content:       "批次 " + batch.BatchName + " 风险等级已升至高风险，请关注",
		RelatedID:     batch.ID,
		RelatedType:   "batch",
		Status:        "unread",
		Priority:      "urgent",
		ScheduledAt:   time.Now(),
		SentAt:        time.Now(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	query := `INSERT INTO notifications (id, user_id, type, title, content, related_id, related_type, status, priority, scheduled_at, sent_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`
	_, err := db.Pool.Exec(ctx, query, notification.ID, notification.UserID, notification.Type, notification.Title, notification.Content, notification.RelatedID, notification.RelatedType, notification.Status, notification.Priority, notification.ScheduledAt, notification.SentAt, notification.CreatedAt, notification.UpdatedAt)
	return err
}

func (s *NotificationService) GetUserNotifications(ctx context.Context, userID string) ([]schemas.NotificationDTO, error) {
	query := `SELECT id, user_id, type, title, content, related_id, related_type, status, priority, created_at FROM notifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50`
	rows, err := db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []schemas.NotificationDTO
	for rows.Next() {
		var n schemas.NotificationDTO
		err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Content, &n.RelatedID, &n.RelatedType, &n.Status, &n.Priority, &n.CreatedAt)
		if err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}
	return notifications, nil
}

func (s *NotificationService) MarkAsRead(ctx context.Context, notificationID string) error {
	query := `UPDATE notifications SET status = 'read', updated_at = $1 WHERE id = $2`
	_, err := db.Pool.Exec(ctx, query, time.Now(), notificationID)
	return err
}

func (s *NotificationService) MarkAllAsRead(ctx context.Context, userID string) error {
	query := `UPDATE notifications SET status = 'read', updated_at = $1 WHERE user_id = $2`
	_, err := db.Pool.Exec(ctx, query, time.Now(), userID)
	return err
}

func (s *NotificationService) GetUnreadCount(ctx context.Context, userID string) (int, error) {
	query := `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND status = 'unread'`
	var count int
	err := db.Pool.QueryRow(ctx, query, userID).Scan(&count)
	return count, err
}
