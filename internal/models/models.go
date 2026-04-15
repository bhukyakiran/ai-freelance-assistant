package models

import (
	"time"

	"gorm.io/gorm"
)

// Platform represents a freelancing platform
type Platform string

const (
	PlatformUpwork     Platform = "upwork"
	PlatformFiverr     Platform = "fiverr"
	PlatformFreelancer Platform = "freelancer"
)

// ProjectStatus represents the current state of a project
type ProjectStatus string

const (
	StatusActive    ProjectStatus = "active"
	StatusDelivered ProjectStatus = "delivered"
	StatusRevision  ProjectStatus = "revision"
	StatusClosed    ProjectStatus = "closed"
)

// Client represents a client from any platform
type Client struct {
	gorm.Model
	Name        string    `json:"name" gorm:"not null"`
	Platform    Platform  `json:"platform" gorm:"not null"`
	ExternalID  string    `json:"external_id" gorm:"uniqueIndex:idx_platform_external"`
	Email       string    `json:"email"`
	Country     string    `json:"country"`
	Rating      float32   `json:"rating"`
	TotalSpent  float64   `json:"total_spent"`
	LastContact time.Time `json:"last_contact"`
	Projects    []Project `json:"projects,omitempty"`
	Messages    []Message `json:"messages,omitempty"`
}

// Project represents a freelance project/order
type Project struct {
	gorm.Model
	Title       string        `json:"title" gorm:"not null"`
	Platform    Platform      `json:"platform" gorm:"not null"`
	ClientID    uint          `json:"client_id"`
	Client      Client        `json:"client,omitempty"`
	Status      ProjectStatus `json:"status" gorm:"default:'active'"`
	Budget      float64       `json:"budget"`
	Deadline    time.Time     `json:"deadline"`
	Description string        `json:"description"`
	ExternalID  string        `json:"external_id"`
	Messages    []Message     `json:"messages,omitempty"`
}

// Message represents a chat message with a client
type Message struct {
	gorm.Model
	ClientID   uint      `json:"client_id"`
	ProjectID  uint      `json:"project_id"`
	Content    string    `json:"content" gorm:"not null"`
	SentByMe   bool      `json:"sent_by_me"`
	Platform   Platform  `json:"platform"`
	ReadAt     *time.Time `json:"read_at"`
	ExternalID string    `json:"external_id"`
}

// Proposal represents a job proposal/bid
type Proposal struct {
	gorm.Model
	JobTitle       string   `json:"job_title"`
	JobDescription string   `json:"job_description"`
	Platform       Platform `json:"platform"`
	Content        string   `json:"content"`
	BidAmount      float64  `json:"bid_amount"`
	Won            *bool    `json:"won"`
	ExternalID     string   `json:"external_id"`
}
