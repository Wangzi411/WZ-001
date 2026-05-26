package controllers

import (
	"merchant-product-workflow/src/schemas"
	"merchant-product-workflow/src/services"

	"github.com/gofiber/fiber/v2"
)

type ProductController struct {
	service *services.ProductService
}

func NewProductController() *ProductController {
	return &ProductController{
		service: services.NewProductService(),
	}
}

func (c *ProductController) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/health", c.HealthCheck)

	api.Get("/merchants", c.GetMerchants)

	api.Get("/categories", c.GetCategories)

	api.Get("/batches", c.GetBatches)
	api.Get("/batches/:id", c.GetBatchByID)
	api.Get("/batches/:id/statistics", c.GetBatchStatistics)
	api.Get("/batches/:id/applications", c.GetApplicationsByBatchID)
	api.Get("/batches/:id/rejects", c.GetRejectRecordsByBatchID)

	api.Get("/applications", c.GetApplications)
	api.Get("/applications/:id", c.GetApplicationByID)
	api.Post("/applications", c.CreateApplication)
	api.Post("/applications/:id/submit", c.SubmitApplication)
	api.Get("/applications/:id/skus", c.GetSKUsByApplicationID)
	api.Get("/applications/:id/images", c.GetImagesByApplicationID)
	api.Get("/applications/:id/reviews", c.GetReviewNodesByApplicationID)
	api.Get("/applications/:id/score", c.GetDataScore)
	api.Get("/applications/:id/risk", c.GetListingRisk)

	api.Post("/reviews/category", c.ReviewCategory)
	api.Post("/reviews/image", c.ReviewImage)
	api.Post("/reviews/price", c.ReviewPrice)
	api.Post("/reviews/operation", c.OperationConfirm)

	api.Get("/listings", c.GetListingResults)

	api.Get("/statistics/batch", c.GetBatchStatisticsAll)
	api.Get("/statistics/application", c.GetApplicationStatisticsAll)
}

func (c *ProductController) HealthCheck(ctx *fiber.Ctx) error {
	return ctx.JSON(fiber.Map{"status": "ok"})
}

func (c *ProductController) GetMerchants(ctx *fiber.Ctx) error {
	merchants, err := c.service.GetMerchants(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(merchants)
}

func (c *ProductController) GetCategories(ctx *fiber.Ctx) error {
	categories, err := c.service.GetCategories(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(categories)
}

func (c *ProductController) GetBatches(ctx *fiber.Ctx) error {
	batches, err := c.service.GetBatches(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(batches)
}

func (c *ProductController) GetBatchByID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	batch, err := c.service.GetBatchByID(ctx.Context(), id)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(batch)
}

func (c *ProductController) GetBatchStatisticsAll(ctx *fiber.Ctx) error {
	stats, err := c.service.GetBatchStatistics(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}

func (c *ProductController) GetApplicationStatisticsAll(ctx *fiber.Ctx) error {
	stats, err := c.service.GetApplicationStatistics(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}

func (c *ProductController) GetApplicationsByBatchID(ctx *fiber.Ctx) error {
	batchID := ctx.Params("id")
	apps, err := c.service.GetApplications(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	var filtered []schemas.ProductApplicationDTO
	for _, app := range apps {
		if app.BatchID == batchID {
			filtered = append(filtered, app)
		}
	}

	return ctx.JSON(filtered)
}

func (c *ProductController) GetRejectRecordsByBatchID(ctx *fiber.Ctx) error {
	batchID := ctx.Params("id")
	records, err := c.service.GetRejectRecordsByBatchID(ctx.Context(), batchID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(records)
}

func (c *ProductController) GetApplications(ctx *fiber.Ctx) error {
	apps, err := c.service.GetApplications(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(apps)
}

func (c *ProductController) GetApplicationByID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	app, err := c.service.GetApplicationByID(ctx.Context(), id)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(app)
}

func (c *ProductController) CreateApplication(ctx *fiber.Ctx) error {
	var req schemas.CreateApplicationRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	app, err := c.service.CreateApplication(ctx.Context(), &req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(app)
}

func (c *ProductController) SubmitApplication(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := c.service.SubmitApplication(ctx.Context(), id)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "application submitted successfully"})
}

func (c *ProductController) GetSKUsByApplicationID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	skus, err := c.service.GetSKUsByApplicationID(ctx.Context(), id)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(skus)
}

func (c *ProductController) GetImagesByApplicationID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	images, err := c.service.GetImagesByApplicationID(ctx.Context(), id)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(images)
}

func (c *ProductController) GetReviewNodesByApplicationID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	nodes, err := c.service.GetReviewNodesByApplicationID(ctx.Context(), id)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(nodes)
}

func (c *ProductController) GetDataScore(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	score, err := c.service.GetDataScore(ctx.Context(), id)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(score)
}

func (c *ProductController) GetListingRisk(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	risk, err := c.service.GetListingRisk(ctx.Context(), id)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(risk)
}

func (c *ProductController) ReviewCategory(ctx *fiber.Ctx) error {
	var req schemas.ReviewRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	err := c.service.ReviewCategory(ctx.Context(), &req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "category review completed"})
}

func (c *ProductController) ReviewImage(ctx *fiber.Ctx) error {
	var req schemas.ImageReviewRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	err := c.service.ReviewImage(ctx.Context(), &req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "image review completed"})
}

func (c *ProductController) ReviewPrice(ctx *fiber.Ctx) error {
	var req schemas.ReviewRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	err := c.service.ReviewPrice(ctx.Context(), &req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "price review completed"})
}

func (c *ProductController) OperationConfirm(ctx *fiber.Ctx) error {
	var req schemas.ReviewRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	err := c.service.OperationConfirm(ctx.Context(), &req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "operation confirm completed"})
}

func (c *ProductController) GetListingResults(ctx *fiber.Ctx) error {
	results, err := c.service.GetListingResults(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(results)
}

func (c *ProductController) GetBatchStatistics(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	apps, err := c.service.GetApplications(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	var batchApps []schemas.ProductApplicationDTO
	for _, app := range apps {
		if app.BatchID == id {
			batchApps = append(batchApps, app)
		}
	}

	approved := 0
	rejected := 0
	pending := 0

	for _, app := range batchApps {
		switch app.Status {
		case "approved":
			approved++
		case "rejected":
			rejected++
		default:
			pending++
		}
	}

	return ctx.JSON(fiber.Map{
		"total":    len(batchApps),
		"approved": approved,
		"rejected": rejected,
		"pending":  pending,
	})
}
