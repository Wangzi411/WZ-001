package validators

import (
	"fmt"
	"merchant-product-workflow/src/schemas"
	"regexp"
	"strings"
)

type Validator struct {
	errors map[string]string
}

func NewValidator() *Validator {
	return &Validator{
		errors: make(map[string]string),
	}
}

func (v *Validator) ValidateMerchant(merchant *schemas.MerchantDTO) bool {
	if strings.TrimSpace(merchant.Name) == "" {
		v.errors["name"] = "商家名称不能为空"
	}
	if strings.TrimSpace(merchant.Code) == "" {
		v.errors["code"] = "商家编码不能为空"
	}
	if !regexp.MustCompile(`^[A-Z0-9]{3,10}$`).MatchString(merchant.Code) {
		v.errors["code"] = "商家编码必须为3-10位大写字母或数字"
	}
	if strings.TrimSpace(merchant.Category) == "" {
		v.errors["category"] = "商家类目不能为空"
	}
	return len(v.errors) == 0
}

func (v *Validator) ValidateApplication(app *schemas.CreateApplicationRequest) bool {
	if strings.TrimSpace(app.MerchantID) == "" {
		v.errors["merchant_id"] = "商家ID不能为空"
	}
	if strings.TrimSpace(app.ProductName) == "" {
		v.errors["product_name"] = "商品名称不能为空"
	}
	if strings.TrimSpace(app.ProductCode) == "" {
		v.errors["product_code"] = "商品编码不能为空"
	}
	if strings.TrimSpace(app.CategoryID) == "" {
		v.errors["category_id"] = "类目ID不能为空"
	}
	if strings.TrimSpace(app.SubmitterID) == "" {
		v.errors["submitter_id"] = "提交人ID不能为空"
	}
	return len(v.errors) == 0
}

func (v *Validator) ValidateSKU(sku *schemas.SKUDTO) bool {
	if strings.TrimSpace(sku.SKUCode) == "" {
		v.errors["sku_code"] = "SKU编码不能为空"
	}
	if strings.TrimSpace(sku.SKUName) == "" {
		v.errors["sku_name"] = "SKU名称不能为空"
	}
	if sku.Price <= 0 {
		v.errors["price"] = "价格必须大于0"
	}
	if sku.Price > 1000000 {
		v.errors["price"] = "价格不能超过1000000"
	}
	return len(v.errors) == 0
}

func (v *Validator) ValidateReviewRequest(req *schemas.ReviewRequest) bool {
	if strings.TrimSpace(req.ApplicationID) == "" {
		v.errors["application_id"] = "申请ID不能为空"
	}
	if strings.TrimSpace(req.NodeType) == "" {
		v.errors["node_type"] = "审核节点类型不能为空"
	}
	if strings.TrimSpace(req.Status) == "" {
		v.errors["status"] = "审核状态不能为空"
	}
	if req.Status != "approved" && req.Status != "rejected" {
		v.errors["status"] = "审核状态必须为approved或rejected"
	}
	return len(v.errors) == 0
}

func (v *Validator) ValidateBatch(batch *schemas.BatchDTO) bool {
	if strings.TrimSpace(batch.BatchCode) == "" {
		v.errors["batch_code"] = "批次编码不能为空"
	}
	if strings.TrimSpace(batch.BatchName) == "" {
		v.errors["batch_name"] = "批次名称不能为空"
	}
	if strings.TrimSpace(batch.MerchantID) == "" {
		v.errors["merchant_id"] = "商家ID不能为空"
	}
	return len(v.errors) == 0
}

func (v *Validator) GetErrors() map[string]string {
	return v.errors
}

func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

func (v *Validator) GetErrorMessage() string {
	var msgs []string
	for _, msg := range v.errors {
		msgs = append(msgs, msg)
	}
	return strings.Join(msgs, "; ")
}

func ValidateProductCode(code string) error {
	if len(code) < 3 || len(code) > 50 {
		return fmt.Errorf("商品编码长度必须在3-50之间")
	}
	if !regexp.MustCompile(`^[A-Z0-9-_]+$`).MatchString(code) {
		return fmt.Errorf("商品编码只能包含大写字母、数字、下划线和连字符")
	}
	return nil
}

func ValidatePhone(phone string) error {
	if phone == "" {
		return nil
	}
	if !regexp.MustCompile(`^1[3-9]\d{9}$`).MatchString(phone) {
		return fmt.Errorf("手机号格式不正确")
	}
	return nil
}

func ValidateEmail(email string) error {
	if email == "" {
		return nil
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`).MatchString(email) {
		return fmt.Errorf("邮箱格式不正确")
	}
	return nil
}

func ValidatePrice(price float64) error {
	if price < 0 {
		return fmt.Errorf("价格不能为负数")
	}
	if price > 1000000 {
		return fmt.Errorf("价格不能超过1000000")
	}
	return nil
}

func ValidateDiscount(discount float64) error {
	if discount < 0 || discount > 100 {
		return fmt.Errorf("折扣必须在0-100之间")
	}
	return nil
}
