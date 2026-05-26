package seed

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"merchant-product-workflow/src/db"
	"merchant-product-workflow/src/models"
)

func Run() error {
	ctx := context.Background()

	if err := seedMerchants(ctx); err != nil {
		return fmt.Errorf("failed to seed merchants: %w", err)
	}

	if err := seedCategoryTemplates(ctx); err != nil {
		return fmt.Errorf("failed to seed categories: %w", err)
	}

	if err := seedPriceRules(ctx); err != nil {
		return fmt.Errorf("failed to seed price rules: %w", err)
	}

	if err := seedBatches(ctx); err != nil {
		return fmt.Errorf("failed to seed batches: %w", err)
	}

	if err := seedApplications(ctx); err != nil {
		return fmt.Errorf("failed to seed applications: %w", err)
	}

	log.Println("Seed data inserted successfully")
	return nil
}

func seedMerchants(ctx context.Context) error {
	merchants := []models.Merchant{
		{ID: uuid.New().String(), Name: "优品数码专营店", Code: "M001", Category: "数码", Status: "active", ContactPerson: "张三", ContactPhone: "13800138001", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "时尚潮流服饰", Code: "M002", Category: "服装", Status: "active", ContactPerson: "李四", ContactPhone: "13800138002", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "家居生活馆", Code: "M003", Category: "家居", Status: "active", ContactPerson: "王五", ContactPhone: "13800138003", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "美妆护肤旗舰店", Code: "M004", Category: "美妆", Status: "active", ContactPerson: "赵六", ContactPhone: "13800138004", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "食品零食铺", Code: "M005", Category: "食品", Status: "active", ContactPerson: "钱七", ContactPhone: "13800138005", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "运动户外专营", Code: "M006", Category: "运动", Status: "active", ContactPerson: "孙八", ContactPhone: "13800138006", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "图书音像店", Code: "M007", Category: "图书", Status: "active", ContactPerson: "周九", ContactPhone: "13800138007", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "玩具母婴坊", Code: "M008", Category: "母婴", Status: "active", ContactPerson: "吴十", ContactPhone: "13800138008", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "汽车配件商城", Code: "M009", Category: "汽车", Status: "active", ContactPerson: "郑十一", ContactPhone: "13800138009", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "电脑办公专家", Code: "M010", Category: "电脑", Status: "active", ContactPerson: "陈十二", ContactPhone: "13800138010", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	for _, m := range merchants {
		query := `INSERT INTO merchants (id, name, code, category, status, contact_person, contact_phone, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
		_, err := db.Pool.Exec(ctx, query, m.ID, m.Name, m.Code, m.Category, m.Status, m.ContactPerson, m.ContactPhone, m.CreatedAt, m.UpdatedAt)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d merchants", len(merchants))
	return nil
}

func seedCategoryTemplates(ctx context.Context) error {
	categories := []models.CategoryTemplate{
		{ID: uuid.New().String(), Name: "手机通讯", Code: "CAT001", ParentID: "", RequiredAttr: "品牌,型号,颜色,内存,存储", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "电脑整机", Code: "CAT002", ParentID: "", RequiredAttr: "品牌,型号,CPU,内存,硬盘,显卡", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "服装", Code: "CAT003", ParentID: "", RequiredAttr: "品牌,款式,材质,尺码,颜色", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "美妆护肤", Code: "CAT004", ParentID: "", RequiredAttr: "品牌,功效,规格,保质期", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "食品饮料", Code: "CAT005", ParentID: "", RequiredAttr: "品牌,口味,规格,保质期,产地", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "家居用品", Code: "CAT006", ParentID: "", RequiredAttr: "品牌,材质,尺寸,颜色", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "运动户外", Code: "CAT007", ParentID: "", RequiredAttr: "品牌,材质,功能,适用场景", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "母婴玩具", Code: "CAT008", ParentID: "", RequiredAttr: "品牌,适用年龄,材质,3C认证", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "图书", Code: "CAT009", ParentID: "", RequiredAttr: "书名,作者,出版社,ISBN,出版日期", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "汽车用品", Code: "CAT010", ParentID: "", RequiredAttr: "品牌,型号,适用车型,材质", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	for _, c := range categories {
		query := `INSERT INTO category_templates (id, name, code, parent_id, required_attr, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
		_, err := db.Pool.Exec(ctx, query, c.ID, c.Name, c.Code, c.ParentID, c.RequiredAttr, c.Status, c.CreatedAt, c.UpdatedAt)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d categories", len(categories))
	return nil
}

func seedPriceRules(ctx context.Context) error {
	categories, err := getCategories(ctx)
	if err != nil {
		return err
	}

	rules := []models.PriceRule{
		{ID: uuid.New().String(), CategoryID: categories[0].ID, RuleName: "手机通讯价格规则", MinPrice: 500, MaxPrice: 20000, MinDiscount: 0, MaxDiscount: 50, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), CategoryID: categories[1].ID, RuleName: "电脑整机价格规则", MinPrice: 2000, MaxPrice: 50000, MinDiscount: 0, MaxDiscount: 40, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), CategoryID: categories[2].ID, RuleName: "服装价格规则", MinPrice: 20, MaxPrice: 2000, MinDiscount: 0, MaxDiscount: 70, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), CategoryID: categories[3].ID, RuleName: "美妆护肤价格规则", MinPrice: 10, MaxPrice: 5000, MinDiscount: 0, MaxDiscount: 60, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), CategoryID: categories[4].ID, RuleName: "食品饮料价格规则", MinPrice: 5, MaxPrice: 500, MinDiscount: 0, MaxDiscount: 80, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), CategoryID: categories[5].ID, RuleName: "家居用品价格规则", MinPrice: 10, MaxPrice: 5000, MinDiscount: 0, MaxDiscount: 60, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), CategoryID: categories[6].ID, RuleName: "运动户外价格规则", MinPrice: 50, MaxPrice: 10000, MinDiscount: 0, MaxDiscount: 50, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), CategoryID: categories[7].ID, RuleName: "母婴玩具价格规则", MinPrice: 10, MaxPrice: 3000, MinDiscount: 0, MaxDiscount: 50, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), CategoryID: categories[8].ID, RuleName: "图书价格规则", MinPrice: 5, MaxPrice: 500, MinDiscount: 0, MaxDiscount: 30, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), CategoryID: categories[9].ID, RuleName: "汽车用品价格规则", MinPrice: 20, MaxPrice: 10000, MinDiscount: 0, MaxDiscount: 50, RiskLevel: "normal", Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	for _, r := range rules {
		query := `INSERT INTO price_rules (id, category_id, rule_name, min_price, max_price, min_discount, max_discount, risk_level, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
		_, err := db.Pool.Exec(ctx, query, r.ID, r.CategoryID, r.RuleName, r.MinPrice, r.MaxPrice, r.MinDiscount, r.MaxDiscount, r.RiskLevel, r.Status, r.CreatedAt, r.UpdatedAt)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d price rules", len(rules))
	return nil
}

func getCategories(ctx context.Context) ([]models.CategoryTemplate, error) {
	query := `SELECT id, name, code, parent_id, required_attr, status, created_at, updated_at FROM category_templates`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.CategoryTemplate
	for rows.Next() {
		var c models.CategoryTemplate
		err := rows.Scan(&c.ID, &c.Name, &c.Code, &c.ParentID, &c.RequiredAttr, &c.Status, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func getMerchants(ctx context.Context) ([]models.Merchant, error) {
	query := `SELECT id, name, code, category, status, contact_person, contact_phone, created_at, updated_at FROM merchants`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var merchants []models.Merchant
	for rows.Next() {
		var m models.Merchant
		err := rows.Scan(&m.ID, &m.Name, &m.Code, &m.Category, &m.Status, &m.ContactPerson, &m.ContactPhone, &m.CreatedAt, &m.UpdatedAt)
		if err != nil {
			return nil, err
		}
		merchants = append(merchants, m)
	}
	return merchants, nil
}

func seedBatches(ctx context.Context) error {
	merchants, err := getMerchants(ctx)
	if err != nil {
		return err
	}

	batches := []models.Batch{
		{ID: merchants[0].ID, BatchCode: "BATCH001", BatchName: "2024春季新品第一批", MerchantID: merchants[0].ID, Status: "pending", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "normal", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: merchants[1].ID, BatchCode: "BATCH002", BatchName: "2024春季新品第二批", MerchantID: merchants[1].ID, Status: "pending", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "normal", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: merchants[2].ID, BatchCode: "BATCH003", BatchName: "家居用品上新", MerchantID: merchants[2].ID, Status: "pending", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "normal", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: merchants[3].ID, BatchCode: "BATCH004", BatchName: "美妆护肤新品", MerchantID: merchants[3].ID, Status: "completed", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "normal", CreatedAt: time.Now().Add(-7 * 24 * time.Hour), UpdatedAt: time.Now()},
		{ID: merchants[4].ID, BatchCode: "BATCH005", BatchName: "食品零食上新", MerchantID: merchants[4].ID, Status: "pending", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "normal", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: merchants[5].ID, BatchCode: "BATCH006", BatchName: "运动装备上新", MerchantID: merchants[5].ID, Status: "pending", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "normal", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: merchants[6].ID, BatchCode: "BATCH007", BatchName: "图书音像上新", MerchantID: merchants[6].ID, Status: "rejected", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "high", CreatedAt: time.Now().Add(-5 * 24 * time.Hour), UpdatedAt: time.Now()},
		{ID: merchants[7].ID, BatchCode: "BATCH008", BatchName: "母婴玩具上新", MerchantID: merchants[7].ID, Status: "pending", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "normal", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: merchants[8].ID, BatchCode: "BATCH009", BatchName: "汽车配件上新", MerchantID: merchants[8].ID, Status: "pending", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "normal", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: merchants[9].ID, BatchCode: "BATCH010", BatchName: "电脑办公上新", MerchantID: merchants[9].ID, Status: "pending", TotalCount: 0, ApprovedCount: 0, RejectedCount: 0, PendingCount: 0, RiskLevel: "normal", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	for _, b := range batches {
		query := `INSERT INTO batches (id, batch_code, batch_name, merchant_id, status, total_count, approved_count, rejected_count, pending_count, risk_level, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
		_, err := db.Pool.Exec(ctx, query, b.ID, b.BatchCode, b.BatchName, b.MerchantID, b.Status, b.TotalCount, b.ApprovedCount, b.RejectedCount, b.PendingCount, b.RiskLevel, b.CreatedAt, b.UpdatedAt)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d batches", len(batches))
	return nil
}

func seedApplications(ctx context.Context) error {
	merchants, err := getMerchants(ctx)
	if err != nil {
		return err
	}

	categories, err := getCategories(ctx)
	if err != nil {
		return err
	}

	products := []struct {
		ProductName  string
		ProductCode  string
		MerchantIdx  int
		CategoryIdx  int
		Status       string
		CurrentStage string
		Completeness float64
	}{
		{"iPhone 15 Pro Max 256G", "P001", 0, 0, "approved", "completed", 95},
		{"iPhone 15 128G", "P002", 0, 0, "approved", "completed", 90},
		{"MacBook Pro 14寸 M3", "P003", 0, 1, "approved", "completed", 92},
		{"ThinkPad X1 Carbon", "P004", 0, 1, "submitted", "category_review", 85},
		{"春季新款连衣裙", "P005", 1, 2, "approved", "completed", 88},
		{"夏季T恤男款", "P006", 1, 2, "submitted", "image_review", 82},
		{"休闲裤女款", "P007", 1, 2, "rejected", "category_review", 65},
		{"SK-II神仙水230ml", "P008", 2, 3, "approved", "completed", 95},
		{"雅诗兰黛小棕瓶", "P009", 2, 3, "submitted", "price_review", 87},
		{"兰蔻粉水400ml", "P010", 2, 3, "submitted", "operation_confirm", 91},
		{"进口坚果礼盒", "P011", 3, 4, "approved", "completed", 93},
		{"有机牛奶1L*12盒", "P012", 3, 4, "submitted", "category_review", 80},
		{"进口红酒750ml", "P013", 3, 4, "rejected", "image_review", 72},
		{"北欧风沙发", "P014", 4, 5, "approved", "completed", 89},
		{"实木餐桌", "P015", 4, 5, "submitted", "category_review", 84},
		{"乳胶床垫1.8米", "P016", 4, 5, "draft", "submit", 55},
		{"瑜伽垫加厚", "P017", 5, 6, "approved", "completed", 86},
		{"跑步机家用", "P018", 5, 6, "submitted", "price_review", 83},
		{"登山背包60L", "P019", 5, 6, "rejected", "operation_confirm", 78},
		{"儿童积木玩具", "P020", 6, 7, "approved", "completed", 94},
		{"婴儿推车轻便", "P021", 6, 7, "submitted", "image_review", 81},
		{"儿童滑板车", "P022", 6, 7, "draft", "submit", 50},
		{"编程入门书籍", "P023", 7, 8, "rejected", "category_review", 68},
		{"儿童绘本套装", "P024", 7, 8, "rejected", "image_review", 70},
		{"汽车脚垫全包围", "P025", 8, 9, "approved", "completed", 87},
		{"车载空气净化器", "P026", 8, 9, "submitted", "category_review", 79},
		{"行车记录仪", "P027", 8, 9, "draft", "submit", 45},
		{"游戏台式机 i9", "P028", 9, 1, "approved", "completed", 96},
		{"机械键盘RGB", "P029", 9, 1, "submitted", "image_review", 88},
		{"无线鼠标静音", "P030", 9, 1, "draft", "submit", 60},
		{"华为Mate 60 Pro", "P031", 0, 0, "submitted", "price_review", 89},
		{"小米14 Ultra", "P032", 0, 0, "approved", "completed", 92},
		{"联想拯救者游戏本", "P033", 0, 1, "submitted", "operation_confirm", 85},
		{"戴尔显示器27寸", "P034", 0, 1, "draft", "submit", 52},
		{"阿迪达斯运动鞋", "P035", 1, 2, "approved", "completed", 90},
		{"Nike运动T恤", "P036", 1, 2, "submitted", "category_review", 83},
		{"轻薄羽绒服", "P037", 1, 2, "rejected", "price_review", 75},
		{"海蓝之谜面霜60ml", "P038", 2, 3, "approved", "completed", 94},
		{"娇韵诗双萃精华", "P039", 2, 3, "submitted", "image_review", 86},
		{"资生堂红腰子", "P040", 2, 3, "draft", "submit", 48},
		{"进口巧克力礼盒", "P041", 3, 4, "approved", "completed", 91},
		{"精品咖啡豆500g", "P042", 3, 4, "submitted", "category_review", 82},
		{"有机茶叶礼盒", "P043", 3, 4, "rejected", "operation_confirm", 77},
		{"智能扫地机器人", "P044", 4, 5, "approved", "completed", 93},
		{"智能音箱Pro", "P045", 4, 5, "submitted", "image_review", 81},
		{"电动牙刷成人", "P046", 4, 5, "draft", "submit", 58},
		{"筋膜枪专业版", "P047", 5, 6, "approved", "completed", 88},
		{"智能手环运动版", "P048", 5, 6, "submitted", "price_review", 84},
		{"健身弹力带套装", "P049", 5, 6, "rejected", "category_review", 71},
		{"儿童自行车14寸", "P050", 6, 7, "approved", "completed", 89},
	}

	for _, p := range products {
		appID := uuid.New().String()
		submittedAt := time.Now().Add(-time.Duration(len(p.ProductCode)) * 24 * time.Hour)

		app := models.ProductApplication{
			ID:               appID,
			BatchID:         merchants[p.MerchantIdx].ID,
			MerchantID:      merchants[p.MerchantIdx].ID,
			ProductName:     p.ProductName,
			ProductCode:     p.ProductCode,
			CategoryID:      categories[p.CategoryIdx].ID,
			Status:          p.Status,
			DataCompleteness: p.Completeness,
			CurrentStage:    p.CurrentStage,
			SubmitterID:     "U001",
			SubmitterName:   "商家运营",
			SubmittedAt:     &submittedAt,
			CreatedAt:       time.Now().Add(-10 * 24 * time.Hour),
			UpdatedAt:       time.Now(),
		}

		query := `INSERT INTO product_applications (id, batch_id, merchant_id, product_name, product_code, category_id, status, data_completeness, current_stage, submitter_id, submitter_name, submitted_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`
		_, err := db.Pool.Exec(ctx, query, app.ID, app.BatchID, app.MerchantID, app.ProductName, app.ProductCode, app.CategoryID, app.Status, app.DataCompleteness, app.CurrentStage, app.SubmitterID, app.SubmitterName, app.SubmittedAt, app.CreatedAt, app.UpdatedAt)
		if err != nil {
			return err
		}

		sku := models.SKU{
			ID:            uuid.New().String(),
			ApplicationID: appID,
			SKUCode:       p.ProductCode + "-SKU001",
			SKUName:       p.ProductName + "-标准版",
			Price:         float64(1000 + len(p.ProductCode)*100),
			CostPrice:     float64(800 + len(p.ProductCode)*80),
			MarketPrice:   float64(1200 + len(p.ProductCode)*120),
			Stock:         100 + len(p.ProductCode)*10,
			Attributes:    `{"颜色":"黑色","尺码":"标准"}`,
			Status:        "active",
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		skuQuery := `INSERT INTO skus (id, application_id, sku_code, sku_name, price, cost_price, market_price, stock, attributes, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
		_, err = db.Pool.Exec(ctx, skuQuery, sku.ID, sku.ApplicationID, sku.SKUCode, sku.SKUName, sku.Price, sku.CostPrice, sku.MarketPrice, sku.Stock, sku.Attributes, sku.Status, sku.CreatedAt, sku.UpdatedAt)
		if err != nil {
			return err
		}

		imageTypes := []string{"main", "detail", "detail", "detail", "detail"}
		for i, imgType := range imageTypes {
			img := models.ProductImage{
				ID:            uuid.New().String(),
				ApplicationID: appID,
				ImageType:     imgType,
				ImageURL:      fmt.Sprintf("https://example.com/images/%s_%d.jpg", p.ProductCode, i),
				ImageName:     fmt.Sprintf("%s_%d.jpg", p.ProductCode, i),
				Status:        "approved",
				UploadedAt:    time.Now().Add(-5 * 24 * time.Hour),
				CreatedAt:     time.Now().Add(-5 * 24 * time.Hour),
				UpdatedAt:     time.Now(),
			}
			if p.Status == "rejected" && i == 0 {
				img.Status = "rejected"
				img.RejectReason = "图片不清晰"
			}
			imgQuery := `INSERT INTO product_images (id, application_id, image_type, image_url, image_name, status, reject_reason, uploaded_at, reviewed_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
			_, err = db.Pool.Exec(ctx, imgQuery, img.ID, img.ApplicationID, img.ImageType, img.ImageURL, img.ImageName, img.Status, img.RejectReason, img.UploadedAt, img.ReviewedAt, img.CreatedAt, img.UpdatedAt)
			if err != nil {
				return err
			}
		}

		reviewNodes := []struct {
			NodeType string
			NodeName string
			Status   string
		}{
			{"category_review", "类目属性复核", "approved"},
			{"image_review", "主图素材复核", "approved"},
			{"price_review", "价格风险评估", "approved"},
			{"operation_confirm", "运营确认", "approved"},
		}

		stageMap := map[string]int{
			"submit":             0,
			"category_review":   1,
			"image_review":      2,
			"price_review":      3,
			"operation_confirm": 4,
			"completed":         4,
		}

		currentIdx := stageMap[p.CurrentStage]
		if p.CurrentStage == "completed" {
			currentIdx = 3
		}

		for i, node := range reviewNodes {
			status := "pending"
			if i < currentIdx {
				status = "approved"
			} else if i == currentIdx {
				if p.Status == "rejected" {
					status = "rejected"
				} else if p.Status == "draft" {
					status = "pending"
				} else {
					status = "pending"
				}
			}

			reviewNode := models.ReviewNode{
				ID:            uuid.New().String(),
				ApplicationID: appID,
				NodeType:      node.NodeType,
				NodeName:      node.NodeName,
				Status:        status,
				ReviewerID:    "R001",
				ReviewerName:  "审核员",
				CreatedAt:     time.Now(),
				UpdatedAt:     time.Now(),
			}
			if status != "pending" {
				reviewedAt := time.Now().Add(-time.Duration(currentIdx-i) * 24 * time.Hour)
				reviewNode.ReviewedAt = &reviewedAt
			}
			nodeQuery := `INSERT INTO review_nodes (id, application_id, node_type, node_name, status, reviewer_id, reviewer_name, review_comment, reviewed_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
			_, err = db.Pool.Exec(ctx, nodeQuery, reviewNode.ID, reviewNode.ApplicationID, reviewNode.NodeType, reviewNode.NodeName, reviewNode.Status, reviewNode.ReviewerID, reviewNode.ReviewerName, reviewNode.ReviewComment, reviewNode.ReviewedAt, reviewNode.CreatedAt, reviewNode.UpdatedAt)
			if err != nil {
				return err
			}
		}

		if p.Status == "approved" {
			listingTime := time.Now().Add(-24 * time.Hour)
			listing := models.ListingResult{
				ID:            uuid.New().String(),
				ApplicationID: appID,
				BatchID:       merchants[p.MerchantIdx].ID,
				MerchantID:    merchants[p.MerchantIdx].ID,
				Status:        "listed",
				ListingPrice:  sku.Price,
				ListingTime:   &listingTime,
				ProductURL:    fmt.Sprintf("https://example.com/product/%s", appID),
				CreatedAt:     time.Now(),
				UpdatedAt:     time.Now(),
			}
			listingQuery := `INSERT INTO listing_results (id, application_id, batch_id, merchant_id, status, listing_price, listing_time, product_url, archive_time, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
			_, err = db.Pool.Exec(ctx, listingQuery, listing.ID, listing.ApplicationID, listing.BatchID, listing.MerchantID, listing.Status, listing.ListingPrice, listing.ListingTime, listing.ProductURL, listing.ArchiveTime, listing.CreatedAt, listing.UpdatedAt)
			if err != nil {
				return err
			}
		}

		if p.Status == "rejected" {
			rejectRecord := models.RejectRecord{
				ID:            uuid.New().String(),
				ApplicationID: appID,
				BatchID:       merchants[p.MerchantIdx].ID,
				RejectType:    p.CurrentStage,
				RejectReason:  "资料不符合要求",
				RejectNode:    p.CurrentStage,
				RejecterID:    "R001",
				RejecterName:  "审核员",
				RejectedAt:    time.Now().Add(-12 * time.Hour),
				CreatedAt:     time.Now(),
			}
			rejectQuery := `INSERT INTO reject_records (id, application_id, batch_id, reject_type, reject_reason, reject_node, rejecter_id, rejecter_name, rejected_at, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
			_, err = db.Pool.Exec(ctx, rejectQuery, rejectRecord.ID, rejectRecord.ApplicationID, rejectRecord.BatchID, rejectRecord.RejectType, rejectRecord.RejectReason, rejectRecord.RejectNode, rejectRecord.RejecterID, rejectRecord.RejecterName, rejectRecord.RejectedAt, rejectRecord.CreatedAt)
			if err != nil {
				return err
			}
		}
	}

	log.Printf("Seeded %d applications", len(products))
	return nil
}
