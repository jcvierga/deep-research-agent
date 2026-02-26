package tools

import (
	"encoding/json"
	"fmt"

	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

type SaveFindingsInput struct {
	Question string   `json:"question" description:"The sub-question that was researched"`
	Answer   string   `json:"answer" description:"Summary of findings for this question (max 2000 chars)"`
	Sources  []string `json:"sources" description:"List of source URLs or descriptions"`
}

type SaveFindingsOutput struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type Finding struct {
	Question string   `json:"question"`
	Answer   string   `json:"answer"`
	Sources  []string `json:"sources"`
}

func saveFindingsHandler(ctx tool.Context, input SaveFindingsInput) (SaveFindingsOutput, error) {
	// Truncate answer to 2000 chars
	answer := input.Answer
	if len(answer) > 2000 {
		answer = answer[:2000] + "... [truncated]"
	}

	finding := Finding{
		Question: input.Question,
		Answer:   answer,
		Sources:  input.Sources,
	}

	// Read existing findings from state
	var findings []Finding
	existing, err := ctx.State().Get("findings")
	if err == nil && existing != nil {
		if str, ok := existing.(string); ok {
			_ = json.Unmarshal([]byte(str), &findings)
		}
	}

	findings = append(findings, finding)

	// Serialize and save back to state
	data, err := json.Marshal(findings)
	if err != nil {
		return SaveFindingsOutput{
			Status:  "error",
			Message: fmt.Sprintf("failed to serialize findings: %v", err),
		}, nil
	}

	if err := ctx.State().Set("findings", string(data)); err != nil {
		return SaveFindingsOutput{
			Status:  "error",
			Message: fmt.Sprintf("failed to save state: %v", err),
		}, nil
	}

	return SaveFindingsOutput{
		Status:  "saved",
		Message: fmt.Sprintf("Finding saved for: %s (%d total findings)", input.Question, len(findings)),
	}, nil
}

func NewSaveFindingsTool() (tool.Tool, error) {
	return functiontool.New(functiontool.Config{
		Name:        "save_findings",
		Description: "Save research findings for a sub-question to session state. Call this after researching each sub-question.",
	}, saveFindingsHandler)
}
