package ai

import (
	"fmt"
	"strings"
)

// ProposalGenerator generates AI-powered job proposals
type ProposalGenerator struct {
	claude *ClaudeClient
}

// NewProposalGenerator creates a new ProposalGenerator
func NewProposalGenerator(claude *ClaudeClient) *ProposalGenerator {
	return &ProposalGenerator{claude: claude}
}

// ProposalInput holds the data needed to generate a proposal
type ProposalInput struct {
	JobTitle        string
	JobDescription  string
	Platform        string
	FreelancerBio   string
	RelevantSkills  []string
	Budget          string
	DeliveryTimeDays int
}

// ProposalOutput holds the generated proposal
type ProposalOutput struct {
	Proposal    string  `json:"proposal"`
	FitScore    int     `json:"fit_score"`    // 0-100
	FitReason   string  `json:"fit_reason"`
}

// Generate creates a personalized proposal for a job
func (p *ProposalGenerator) Generate(input ProposalInput) (*ProposalOutput, error) {
	system := "You are an expert freelancer proposal writer with a 95% client satisfaction rate."

	prompt := fmt.Sprintf(`Write a compelling job proposal for this freelancing opportunity.

Platform: %s
Job Title: %s
Job Description:
%s

My Bio: %s
My Relevant Skills: %s
My Budget: %s
Delivery Time: %d days

Instructions:
- Start with the client's specific problem (not "I am applying for...")
- Show 1-2 relevant past experiences briefly
- Explain your approach/process clearly
- End with a confident call to action
- Keep it under 220 words
- Be conversational, not robotic`,
		input.Platform,
		input.JobTitle,
		input.JobDescription,
		input.FreelancerBio,
		strings.Join(input.RelevantSkills, ", "),
		input.Budget,
		input.DeliveryTimeDays,
	)

	proposal, err := p.claude.CompleteWithSystem(prompt, system)
	if err != nil {
		return nil, err
	}

	return &ProposalOutput{
		Proposal:  proposal,
		FitScore:  85, // TODO: implement real scoring
		FitReason: "Skills match job requirements",
	}, nil
}

// AnalyzeJob analyzes a job listing for fit and key points
func (p *ProposalGenerator) AnalyzeJob(jobDescription, mySkills string) (string, error) {
	prompt := fmt.Sprintf(`Analyze this freelance job listing and give me a quick assessment.

Job Description:
%s

My Skills: %s

Provide:
1. FIT SCORE: X/10
2. KEY REQUIREMENTS: (bullet 3-4 main requirements)
3. WATCH OUT: (any red flags or concerns)
4. WINNING ANGLE: (what to emphasize in my proposal)

Be concise and direct.`,
		jobDescription,
		mySkills,
	)

	return p.claude.Complete(prompt)
}
