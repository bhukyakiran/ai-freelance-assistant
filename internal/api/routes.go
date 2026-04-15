package api

import (
	"github.com/gin-gonic/gin"
	"github.com/yourname/freelance-ai/internal/api/handlers"
	"github.com/yourname/freelance-ai/internal/api/middleware"
)

// SetupRoutes configures all API routes
func SetupRoutes(r *gin.Engine, h *handlers.Handler) {
	// Health check (public)
	r.GET("/health", h.HealthCheck)

	// API v1
	v1 := r.Group("/api/v1")
	v1.Use(middleware.Logger())
	v1.Use(middleware.CORS())

	// ── Clients ──────────────────────────────
	clients := v1.Group("/clients")
	{
		clients.GET("/", h.ListClients)                  // GET  /api/v1/clients?platform=upwork
		clients.POST("/", h.CreateClient)                // POST /api/v1/clients
		clients.GET("/:id", h.GetClient)                 // GET  /api/v1/clients/1
		clients.GET("/:id/messages", h.GetClientMessages) // GET  /api/v1/clients/1/messages
	}

	// ── Projects ─────────────────────────────
	projects := v1.Group("/projects")
	{
		projects.GET("/", h.ListProjects)                     // GET  /api/v1/projects?status=active
		projects.POST("/", h.CreateProject)                   // POST /api/v1/projects
		projects.PUT("/:id/status", h.UpdateProjectStatus)    // PUT  /api/v1/projects/1/status
		projects.GET("/deadlines", h.GetUpcomingDeadlines)    // GET  /api/v1/projects/deadlines?days=7
	}

	// ── AI Features ──────────────────────────
	aiRoutes := v1.Group("/ai")
	{
		aiRoutes.POST("/draft-reply", h.DraftReply)          // POST /api/v1/ai/draft-reply
		aiRoutes.POST("/generate-proposal", h.GenerateProposal) // POST /api/v1/ai/generate-proposal
		aiRoutes.POST("/analyze-job", h.AnalyzeJob)          // POST /api/v1/ai/analyze-job
		aiRoutes.POST("/scope-check", h.CheckRevisionScope)  // POST /api/v1/ai/scope-check
	}

	// ── Finance ──────────────────────────────
	finance := v1.Group("/finance")
	{
		finance.GET("/summary", h.GetEarningsSummary) // GET /api/v1/finance/summary
	}
}
