package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yourname/freelance-ai/internal/ai"
	"github.com/yourname/freelance-ai/internal/api"
	"github.com/yourname/freelance-ai/internal/api/handlers"
	"github.com/yourname/freelance-ai/internal/models"
)

func main() {
	// ── Load environment variables ────────────────────────────
	if err := godotenv.Load(); err != nil {
		fmt.Println("⚠️  No .env file found, using system environment variables")
	}

	port := getEnv("PORT", "8080")
	env := getEnv("ENV", "development")

	// ── Setup Gin ─────────────────────────────────────────────
	if env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// ── Connect Database ──────────────────────────────────────
	// Uses SQLite by default (easy to start, no setup required)
	// Switch to PostgreSQL in production by changing the driver
	dbPath := getEnv("DATABASE_URL", "freelanceai.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// Auto-migrate all models
	if err := db.AutoMigrate(
		&models.Client{},
		&models.Project{},
		&models.Message{},
		&models.Proposal{},
	); err != nil {
		log.Fatalf("❌ Failed to migrate database: %v", err)
	}

	// ── Seed demo data ────────────────────────────────────────
	seedDemoData(db)

	// ── Initialize AI client ──────────────────────────────────
	claude := ai.NewClaudeClient()

	// ── Setup HTTP handlers & routes ──────────────────────────
	r := gin.Default()
	h := handlers.NewHandler(db, claude)
	api.SetupRoutes(r, h)

	// ── Start server ──────────────────────────────────────────
	printBanner(port)

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("❌ Server failed: %v", err)
	}
}

// seedDemoData inserts demo clients and projects on first run
func seedDemoData(db *gorm.DB) {
	var count int64
	db.Model(&models.Client{}).Count(&count)
	if count > 0 {
		return // Already seeded
	}

	fmt.Println("🌱 Seeding demo data...")

	clients := []models.Client{
		{
			Name:       "John Smith",
			Platform:   models.PlatformUpwork,
			ExternalID: "upwork-001",
			Country:    "US",
			Rating:     4.9,
			TotalSpent: 5200.00,
		},
		{
			Name:       "Maria Garcia",
			Platform:   models.PlatformFiverr,
			ExternalID: "fiverr-001",
			Country:    "ES",
			Rating:     5.0,
			TotalSpent: 850.00,
		},
		{
			Name:       "Ahmed Hassan",
			Platform:   models.PlatformFreelancer,
			ExternalID: "freelancer-001",
			Country:    "AE",
			Rating:     4.7,
			TotalSpent: 3100.00,
		},
	}

	for i := range clients {
		db.Create(&clients[i])
	}

	fmt.Printf("✅ Created %d demo clients\n", len(clients))
}

// getEnv returns env variable value or a fallback default
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// printBanner prints the startup banner
func printBanner(port string) {
	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════════════╗")
	fmt.Println("║      🤖 AI Freelance Assistant — Running      ║")
	fmt.Println("╠═══════════════════════════════════════════════╣")
	fmt.Printf("║  Server  →  http://localhost:%s              ║\n", port)
	fmt.Println("║  Health  →  http://localhost:" + port + "/health        ║")
	fmt.Println("╠═══════════════════════════════════════════════╣")
	fmt.Println("║  API Endpoints:                               ║")
	fmt.Println("║  GET  /api/v1/clients                         ║")
	fmt.Println("║  GET  /api/v1/projects                        ║")
	fmt.Println("║  GET  /api/v1/projects/deadlines              ║")
	fmt.Println("║  POST /api/v1/ai/draft-reply                  ║")
	fmt.Println("║  POST /api/v1/ai/generate-proposal            ║")
	fmt.Println("║  POST /api/v1/ai/analyze-job                  ║")
	fmt.Println("║  POST /api/v1/ai/scope-check                  ║")
	fmt.Println("║  GET  /api/v1/finance/summary                 ║")
	fmt.Println("╚═══════════════════════════════════════════════╝")
	fmt.Println()
}
