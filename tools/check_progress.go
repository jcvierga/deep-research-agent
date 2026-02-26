package tools

import (
	"encoding/json"
	"fmt"

	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

type CheckProgressInput struct{}

type CheckProgressOutput struct {
	TotalQuestions     int      `json:"total_questions"`
	CompletedQuestions int      `json:"completed_questions"`
	RemainingQuestions []string `json:"remaining_questions"`
	AllComplete        bool     `json:"all_complete"`
}

func checkProgressHandler(ctx tool.Context, _ CheckProgressInput) (CheckProgressOutput, error) {
	// Read sub_questions from state
	var subQuestions []string
	sqRaw, err := ctx.State().Get("sub_questions")
	if err == nil && sqRaw != nil {
		if str, ok := sqRaw.(string); ok {
			_ = json.Unmarshal([]byte(str), &subQuestions)
		}
	}

	if len(subQuestions) == 0 {
		return CheckProgressOutput{
			TotalQuestions:     0,
			CompletedQuestions: 0,
			RemainingQuestions: nil,
			AllComplete:        true,
		}, nil
	}

	// Read existing findings
	var findings []Finding
	findingsRaw, err := ctx.State().Get("findings")
	if err == nil && findingsRaw != nil {
		if str, ok := findingsRaw.(string); ok {
			_ = json.Unmarshal([]byte(str), &findings)
		}
	}

	// Build set of answered questions
	answered := make(map[string]bool)
	for _, f := range findings {
		answered[f.Question] = true
	}

	// Find remaining
	var remaining []string
	for _, q := range subQuestions {
		if !answered[q] {
			remaining = append(remaining, q)
		}
	}

	output := CheckProgressOutput{
		TotalQuestions:     len(subQuestions),
		CompletedQuestions: len(subQuestions) - len(remaining),
		RemainingQuestions: remaining,
		AllComplete:        len(remaining) == 0,
	}

	if output.AllComplete {
		fmt.Println("[check_progress] All sub-questions have been researched.")
	} else {
		fmt.Printf("[check_progress] %d/%d complete, %d remaining\n",
			output.CompletedQuestions, output.TotalQuestions, len(remaining))
	}

	return output, nil
}

func NewCheckProgressTool() (tool.Tool, error) {
	return functiontool.New(functiontool.Config{
		Name:        "check_progress",
		Description: "Check research progress. Returns which sub-questions have been answered and which remain. Call this at the start of each iteration.",
	}, checkProgressHandler)
}
