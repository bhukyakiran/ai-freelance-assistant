package ai

import "fmt"

// ReplyDrafter generates AI-powered client replies
type ReplyDrafter struct {
	claude *ClaudeClient
}

// NewReplyDrafter creates a new ReplyDrafter
func NewReplyDrafter(claude *ClaudeClient) *ReplyDrafter {
	return &ReplyDrafter{claude: claude}
}

// DraftReplyInput holds input data for drafting a reply
type DraftReplyInput struct {
	ClientName     string
	Platform       string // upwork, fiverr, freelancer
	ClientMessage  string
	ProjectContext string
	Tone           string // professional, friendly, firm
}

// DraftReplyOutput holds the AI-generated reply
type DraftReplyOutput struct {
	Reply       string `json:"reply"`
	IsInScope   *bool  `json:"is_in_scope,omitempty"`
	ScopeReason string `json:"scope_reason,omitempty"`
}

// Draft generates an AI reply to a client message
func (r *ReplyDrafter) Draft(input DraftReplyInput) (*DraftReplyOutput, error) {
	if input.Tone == "" {
		input.Tone = "professional"
	}

	system := "You are an expert freelancer assistant helping manage client communications efficiently."

	prompt := fmt.Sprintf(`Draft a reply to this client message.

Platform: %s
Client Name: %s
Tone: %s
Project Context: %s

Client Message:
"%s"

Write a clear, concise, and %s reply.
Keep it under 150 words. Do not include a subject line or greeting prefix.
Just write the message body.`,
		input.Platform,
		input.ClientName,
		input.Tone,
		input.ProjectContext,
		input.ClientMessage,
		input.Tone,
	)

	reply, err := r.claude.CompleteWithSystem(prompt, system)
	if err != nil {
		return nil, err
	}

	return &DraftReplyOutput{Reply: reply}, nil
}

// CheckScope checks if a client revision request is within project scope
func (r *ReplyDrafter) CheckScope(projectDescription, revisionRequest string) (bool, string, error) {
	prompt := fmt.Sprintf(`You are a freelance project manager. Determine if a client's revision request is within the original project scope.

Original Project Description:
%s

Client's Revision Request:
%s

Respond with exactly this format:
IN_SCOPE: true or false
REASON: one sentence explanation`,
		projectDescription,
		revisionRequest,
	)

	result, err := r.claude.Complete(prompt)
	if err != nil {
		return false, "", err
	}

	// Simple parse — look for "true" in the result
	inScope := false
	for _, line := range splitLines(result) {
		if len(line) > 9 && line[:9] == "IN_SCOPE:" {
			val := trim(line[9:])
			inScope = val == "true"
		}
	}

	return inScope, result, nil
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i, c := range s {
		if c == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func trim(s string) string {
	start, end := 0, len(s)-1
	for start <= end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end >= start && (s[end] == ' ' || s[end] == '\t') {
		end--
	}
	return s[start : end+1]
}
