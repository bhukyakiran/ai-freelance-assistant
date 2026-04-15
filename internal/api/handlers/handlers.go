package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourname/freelance-ai/internal/ai"
	"github.com/yourname/freelance-ai/internal/models"
	"gorm.io/gorm"
)

// Handler holds all dependencies for HTTP handlers
type Handler struct {
	DB           *gorm.DB
	Claude       *ai.ClaudeClient
	ReplyDrafter *ai.ReplyDrafter
	ProposalGen  *ai.ProposalGenerator
}

// NewHandler creates a new Handler with all dependencies
func NewHandler(db *gorm.DB, claude *ai.ClaudeClient) *Handler {
	return &Handler{
		DB:           db,
		Claude:       claude,
		ReplyDrafter: ai.NewReplyDrafter(claude),
		ProposalGen:  ai.NewProposalGenerator(claude),
	}
}

// ─────────────────────────────────────────────
// CLIENT HANDLERS
// ─────────────────────────────────────────────

// ListClients returns all clients across all platforms
func (h *Handler) ListClients(c *gin.Context) {
	var clients []models.Client

	query := h.DB.Preload("Projects")

	if platform := c.Query("platform"); platform != "" {
		query = query.Where("platform = ?", platform)
	}

	if err := query.Find(&clients).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"clients": clients, "total": len(clients)})
}

// GetClient returns a single client by ID
func (h *Handler) GetClient(c *gin.Context) {
	id := c.Param("id")
	var client models.Client

	if err := h.DB.Preload("Projects").Preload("Messages").First(&client, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Client not found"})
		return
	}
	c.JSON(http.StatusOK, client)
}

// CreateClient creates a new client
func (h *Handler) CreateClient(c *gin.Context) {
	var client models.Client
	if err := c.ShouldBindJSON(&client); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	client.LastContact = time.Now()

	if err := h.DB.Create(&client).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, client)
}

// GetClientMessages returns all messages for a client
func (h *Handler) GetClientMessages(c *gin.Context) {
	clientID := c.Param("id")
	var messages []models.Message

	if err := h.DB.Where("client_id = ?", clientID).Order("created_at desc").Find(&messages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"messages": messages, "total": len(messages)})
}

// ─────────────────────────────────────────────
// PROJECT HANDLERS
// ─────────────────────────────────────────────

// ListProjects returns all projects
func (h *Handler) ListProjects(c *gin.Context) {
	var projects []models.Project

	query := h.DB.Preload("Client")
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if platform := c.Query("platform"); platform != "" {
		query = query.Where("platform = ?", platform)
	}

	if err := query.Find(&projects).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"projects": projects, "total": len(projects)})
}

// CreateProject creates a new project
func (h *Handler) CreateProject(c *gin.Context) {
	var project models.Project
	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.DB.Create(&project).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, project)
}

// UpdateProjectStatus updates the status of a project
func (h *Handler) UpdateProjectStatus(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		Status models.ProjectStatus `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.DB.Model(&models.Project{}).Where("id = ?", id).Update("status", body.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Status updated", "status": body.Status})
}

// GetUpcomingDeadlines returns projects with deadlines in the next N days
func (h *Handler) GetUpcomingDeadlines(c *gin.Context) {
	days := 7
	if d := c.Query("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil {
			days = parsed
		}
	}

	var projects []models.Project
	deadline := time.Now().AddDate(0, 0, days)

	h.DB.Preload("Client").
		Where("deadline <= ? AND status = ?", deadline, models.StatusActive).
		Order("deadline asc").
		Find(&projects)

	c.JSON(http.StatusOK, gin.H{
		"projects": projects,
		"total":    len(projects),
		"within_days": days,
	})
}

// ─────────────────────────────────────────────
// AI HANDLERS
// ─────────────────────────────────────────────

// DraftReply uses AI to draft a client reply
func (h *Handler) DraftReply(c *gin.Context) {
	var input ai.DraftReplyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := h.ReplyDrafter.Draft(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, output)
}

// GenerateProposal uses AI to generate a job proposal
func (h *Handler) GenerateProposal(c *gin.Context) {
	var input ai.ProposalInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := h.ProposalGen.Generate(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, output)
}

// AnalyzeJob uses AI to analyze a job listing
func (h *Handler) AnalyzeJob(c *gin.Context) {
	var body struct {
		JobDescription string `json:"job_description"`
		MySkills       string `json:"my_skills"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	analysis, err := h.ProposalGen.AnalyzeJob(body.JobDescription, body.MySkills)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"analysis": analysis})
}

// CheckRevisionScope checks if a revision request is in scope
func (h *Handler) CheckRevisionScope(c *gin.Context) {
	var body struct {
		ProjectDescription string `json:"project_description"`
		RevisionRequest    string `json:"revision_request"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	inScope, reason, err := h.ReplyDrafter.CheckScope(body.ProjectDescription, body.RevisionRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"in_scope": inScope,
		"reason":   reason,
	})
}

// ─────────────────────────────────────────────
// FINANCE HANDLERS
// ─────────────────────────────────────────────

// GetEarningsSummary returns an earnings summary across platforms
func (h *Handler) GetEarningsSummary(c *gin.Context) {
	type PlatformEarning struct {
		Platform string  `json:"platform"`
		Total    float64 `json:"total"`
		Count    int64   `json:"count"`
	}

	var results []PlatformEarning

	h.DB.Model(&models.Project{}).
		Select("platform, SUM(budget) as total, COUNT(*) as count").
		Where("status = ?", models.StatusClosed).
		Group("platform").
		Scan(&results)

	var grandTotal float64
	for _, r := range results {
		grandTotal += r.Total
	}

	c.JSON(http.StatusOK, gin.H{
		"platforms":   results,
		"grand_total": grandTotal,
	})
}

// ─────────────────────────────────────────────
// HEALTH CHECK
// ─────────────────────────────────────────────

// HealthCheck returns server health status
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "AI Freelance Assistant",
		"version": "1.0.0",
	})
}
