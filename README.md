# 🤖 AI Freelance Assistant (Go)

Manage all your Fiverr, Upwork & Freelancer.com clients with AI-powered tools.

---

## ⚡ Quick Start (3 steps)

### 1. Install Go
Download from https://go.dev/dl/ (requires Go 1.22+)

### 2. Setup environment
```bash
cp .env.example .env
# Edit .env and add your ANTHROPIC_API_KEY
```

### 3. Run the server
```bash
go mod tidy
go run cmd/server/main.go
```

Server starts at → **http://localhost:8080**

---

## 📡 API Endpoints

### Health Check
```
GET http://localhost:8080/health
```

### Clients
```
GET    /api/v1/clients              # List all clients
GET    /api/v1/clients?platform=upwork  # Filter by platform
POST   /api/v1/clients              # Create client
GET    /api/v1/clients/:id          # Get single client
GET    /api/v1/clients/:id/messages # Get client messages
```

### Projects
```
GET  /api/v1/projects               # List all projects
GET  /api/v1/projects?status=active # Filter by status
POST /api/v1/projects               # Create project
PUT  /api/v1/projects/:id/status    # Update status
GET  /api/v1/projects/deadlines     # Upcoming deadlines (next 7 days)
GET  /api/v1/projects/deadlines?days=14  # Next 14 days
```

### 🤖 AI Features (requires ANTHROPIC_API_KEY)
```
POST /api/v1/ai/draft-reply         # Draft a client reply
POST /api/v1/ai/generate-proposal   # Write a job proposal
POST /api/v1/ai/analyze-job         # Analyze a job listing
POST /api/v1/ai/scope-check         # Check if revision is in scope
```

### Finance
```
GET /api/v1/finance/summary         # Earnings by platform
```

---

## 🧪 Test Examples (curl)

### Draft a client reply
```bash
curl -X POST http://localhost:8080/api/v1/ai/draft-reply \
  -H "Content-Type: application/json" \
  -d '{
    "client_name": "John",
    "platform": "upwork",
    "client_message": "Can you deliver this by tomorrow?",
    "project_context": "Building a REST API for e-commerce",
    "tone": "professional"
  }'
```

### Generate a proposal
```bash
curl -X POST http://localhost:8080/api/v1/ai/generate-proposal \
  -H "Content-Type: application/json" \
  -d '{
    "job_title": "Go REST API Developer",
    "job_description": "Need a senior Go developer to build a REST API with PostgreSQL",
    "platform": "upwork",
    "freelancer_bio": "5 years Go experience, built 20+ APIs",
    "relevant_skills": ["Go", "PostgreSQL", "REST API", "Docker"],
    "budget": "$500",
    "delivery_time_days": 7
  }'
```

### Check revision scope
```bash
curl -X POST http://localhost:8080/api/v1/ai/scope-check \
  -H "Content-Type: application/json" \
  -d '{
    "project_description": "Build a login and signup REST API",
    "revision_request": "Can you also add Google OAuth and a full admin dashboard?"
  }'
```

### Analyze a job
```bash
curl -X POST http://localhost:8080/api/v1/ai/analyze-job \
  -H "Content-Type: application/json" \
  -d '{
    "job_description": "Looking for a Go developer to build microservices...",
    "my_skills": "Go, Docker, Kubernetes, PostgreSQL, REST API"
  }'
```

### Create a client
```bash
curl -X POST http://localhost:8080/api/v1/clients \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Sarah Connor",
    "platform": "upwork",
    "external_id": "upwork-999",
    "country": "US",
    "rating": 4.8
  }'
```

---

## 📁 Project Structure

```
freelance-ai/
├── cmd/server/main.go          ← Entry point (run this)
├── internal/
│   ├── ai/
│   │   ├── claude.go           ← Claude API client
│   │   ├── reply_drafter.go    ← AI reply generation
│   │   └── proposal_gen.go     ← AI proposal writing
│   ├── api/
│   │   ├── handlers/
│   │   │   └── handlers.go     ← All HTTP handlers
│   │   ├── middleware/
│   │   │   └── middleware.go   ← Logger, CORS
│   │   └── routes.go           ← Route definitions
│   └── models/
│       └── models.go           ← DB models
├── .env.example                ← Copy to .env
├── go.mod
└── README.md
```

---

## 🗄️ Database

Uses **SQLite** by default — no setup needed, file created automatically.

Switch to PostgreSQL for production:
```env
DATABASE_URL=postgres://user:password@localhost:5432/freelanceai
```
And change the driver in `cmd/server/main.go`:
```go
import "gorm.io/driver/postgres"
db, err := gorm.Open(postgres.Open(dbPath), &gorm.Config{})
```

---

## 🚀 Production Build

```bash
# Build binary
go build -o freelance-ai cmd/server/main.go

# Run binary
./freelance-ai
```

---

## 🔑 Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `ANTHROPIC_API_KEY` | ✅ Yes | Get from console.anthropic.com |
| `PORT` | No | Default: 8080 |
| `ENV` | No | development / production |
| `DATABASE_URL` | No | Default: freelanceai.db (SQLite) |

---

## 📦 Dependencies

| Package | Purpose |
|---------|---------|
| gin-gonic/gin | HTTP web framework |
| gorm.io/gorm | ORM for database |
| gorm.io/driver/sqlite | SQLite driver |
| joho/godotenv | .env file loading |

---

*Built with Go 1.22+ | Claude AI by Anthropic*
