package schemas

import "time"

type NotificationDTO struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	RelatedID   string    `json:"related_id"`
	RelatedType string    `json:"related_type"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	CreatedAt   time.Time `json:"created_at"`
}

type WorkflowTemplateDTO struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Stages      []Stage  `json:"stages"`
	Status      string   `json:"status"`
}

type Stage struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Order      int    `json:"order"`
	Required   bool   `json:"required"`
	AutoAction string `json:"auto_action,omitempty"`
}

type WorkflowInstanceDTO struct {
	ID           string    `json:"id"`
	TemplateID   string    `json:"template_id"`
	EntityType   string    `json:"entity_type"`
	EntityID     string    `json:"entity_id"`
	CurrentStage int       `json:"current_stage"`
	Status       string    `json:"status"`
	StartedAt    time.Time `json:"started_at"`
	CompletedAt  time.Time `json:"completed_at"`
}

type AuditLogDTO struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	Action     string    `json:"action"`
	EntityType string    `json:"entity_type"`
	EntityID   string    `json:"entity_id"`
	Details    string    `json:"details"`
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
}
