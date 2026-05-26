package main

import (
	"flag"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"merchant-product-workflow/src/api/routes"
	"merchant-product-workflow/src/config"
	"merchant-product-workflow/src/db"
	"merchant-product-workflow/src/seed"
)

var (
	seedFlag = flag.Bool("seed", false, "Run seed data")
)

func main() {
	flag.Parse()

	cfg := config.Load()

	if err := db.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	log.Println("Database connected and schema initialized")

	if *seedFlag {
		log.Println("Running seed data...")
		if err := seed.Run(); err != nil {
			log.Fatalf("Failed to run seed: %v", err)
		}
		log.Println("Seed completed successfully")
		return
	}

	app := fiber.New(fiber.Config{
		AppName: "Merchant Product Workflow API",
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	routes.SetupRoutes(app)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":    "Merchant Product Workflow API",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	addr := cfg.ServerPort
	if addr == "" {
		addr = ":8080"
	} else if addr[0] != ':' {
		addr = ":" + addr
	}

	log.Printf("Starting server on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
