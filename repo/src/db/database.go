package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"merchant-product-workflow/src/config"
)

var Pool *pgxpool.Pool

func Connect(cfg *config.Config) error {
	var err error
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(cfg.GetDSN())
	if err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5

	Pool, err = pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return fmt.Errorf("failed to create pool: %w", err)
	}

	if err = Pool.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping: %w", err)
	}

	return nil
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}

func InitSchema() error {
	ctx := context.Background()
	schema := `
	CREATE TABLE IF NOT EXISTS merchants (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		code VARCHAR(100) UNIQUE NOT NULL,
		category VARCHAR(100),
		status VARCHAR(50) DEFAULT 'active',
		contact_person VARCHAR(100),
		contact_phone VARCHAR(50),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS category_templates (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		code VARCHAR(100) UNIQUE NOT NULL,
		parent_id VARCHAR(36),
		required_attr TEXT,
		status VARCHAR(50) DEFAULT 'active',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS batches (
		id VARCHAR(36) PRIMARY KEY,
		batch_code VARCHAR(100) UNIQUE NOT NULL,
		batch_name VARCHAR(255) NOT NULL,
		merchant_id VARCHAR(36) NOT NULL,
		status VARCHAR(50) DEFAULT 'pending',
		total_count INT DEFAULT 0,
		approved_count INT DEFAULT 0,
		rejected_count INT DEFAULT 0,
		pending_count INT DEFAULT 0,
		risk_level VARCHAR(50) DEFAULT 'normal',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (merchant_id) REFERENCES merchants(id)
	);

	CREATE TABLE IF NOT EXISTS product_applications (
		id VARCHAR(36) PRIMARY KEY,
		batch_id VARCHAR(36) NOT NULL,
		merchant_id VARCHAR(36) NOT NULL,
		product_name VARCHAR(255) NOT NULL,
		product_code VARCHAR(100) UNIQUE NOT NULL,
		category_id VARCHAR(36) NOT NULL,
		status VARCHAR(50) DEFAULT 'draft',
		data_completeness DECIMAL(5,2) DEFAULT 0,
		current_stage VARCHAR(50) DEFAULT 'submit',
		submitter_id VARCHAR(36),
		submitter_name VARCHAR(100),
		submitted_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (batch_id) REFERENCES batches(id),
		FOREIGN KEY (merchant_id) REFERENCES merchants(id),
		FOREIGN KEY (category_id) REFERENCES category_templates(id)
	);

	CREATE TABLE IF NOT EXISTS skus (
		id VARCHAR(36) PRIMARY KEY,
		application_id VARCHAR(36) NOT NULL,
		sku_code VARCHAR(100) UNIQUE NOT NULL,
		sku_name VARCHAR(255) NOT NULL,
		price DECIMAL(10,2) NOT NULL,
		cost_price DECIMAL(10,2),
		market_price DECIMAL(10,2),
		stock INT DEFAULT 0,
		attributes TEXT,
		status VARCHAR(50) DEFAULT 'active',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (application_id) REFERENCES product_applications(id)
	);

	CREATE TABLE IF NOT EXISTS product_images (
		id VARCHAR(36) PRIMARY KEY,
		application_id VARCHAR(36) NOT NULL,
		image_type VARCHAR(50) NOT NULL,
		image_url TEXT NOT NULL,
		image_name VARCHAR(255),
		status VARCHAR(50) DEFAULT 'pending',
		reject_reason TEXT,
		uploaded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		reviewed_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (application_id) REFERENCES product_applications(id)
	);

	CREATE TABLE IF NOT EXISTS review_nodes (
		id VARCHAR(36) PRIMARY KEY,
		application_id VARCHAR(36) NOT NULL,
		node_type VARCHAR(50) NOT NULL,
		node_name VARCHAR(100) NOT NULL,
		status VARCHAR(50) DEFAULT 'pending',
		reviewer_id VARCHAR(36),
		reviewer_name VARCHAR(100),
		review_comment TEXT,
		reviewed_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (application_id) REFERENCES product_applications(id)
	);

	CREATE TABLE IF NOT EXISTS price_rules (
		id VARCHAR(36) PRIMARY KEY,
		category_id VARCHAR(36) NOT NULL,
		rule_name VARCHAR(255) NOT NULL,
		min_price DECIMAL(10,2),
		max_price DECIMAL(10,2),
		min_discount DECIMAL(5,2),
		max_discount DECIMAL(5,2),
		risk_level VARCHAR(50) DEFAULT 'normal',
		status VARCHAR(50) DEFAULT 'active',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (category_id) REFERENCES category_templates(id)
	);

	CREATE TABLE IF NOT EXISTS listing_results (
		id VARCHAR(36) PRIMARY KEY,
		application_id VARCHAR(36) NOT NULL,
		batch_id VARCHAR(36) NOT NULL,
		merchant_id VARCHAR(36) NOT NULL,
		status VARCHAR(50) DEFAULT 'pending',
		listing_price DECIMAL(10,2),
		listing_time TIMESTAMP,
		product_url TEXT,
		archive_time TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (application_id) REFERENCES product_applications(id),
		FOREIGN KEY (batch_id) REFERENCES batches(id),
		FOREIGN KEY (merchant_id) REFERENCES merchants(id)
	);

	CREATE TABLE IF NOT EXISTS reject_records (
		id VARCHAR(36) PRIMARY KEY,
		application_id VARCHAR(36) NOT NULL,
		batch_id VARCHAR(36) NOT NULL,
		reject_type VARCHAR(50) NOT NULL,
		reject_reason TEXT NOT NULL,
		reject_node VARCHAR(100) NOT NULL,
		rejecter_id VARCHAR(36),
		rejecter_name VARCHAR(100),
		rejected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (application_id) REFERENCES product_applications(id),
		FOREIGN KEY (batch_id) REFERENCES batches(id)
	);

	CREATE INDEX IF NOT EXISTS idx_applications_batch ON product_applications(batch_id);
	CREATE INDEX IF NOT EXISTS idx_applications_merchant ON product_applications(merchant_id);
	CREATE INDEX IF NOT EXISTS idx_applications_status ON product_applications(status);
	CREATE INDEX IF NOT EXISTS idx_skus_application ON skus(application_id);
	CREATE INDEX IF NOT EXISTS idx_images_application ON product_images(application_id);
	CREATE INDEX IF NOT EXISTS idx_review_application ON review_nodes(application_id);
	CREATE INDEX IF NOT EXISTS idx_listing_application ON listing_results(application_id);
	CREATE INDEX IF NOT EXISTS idx_reject_application ON reject_records(application_id);
	`

	_, err := Pool.Exec(ctx, schema)
	return err
}
