package agents

import (
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"

	"github.com/javiergarci/deep-research-agent/prompts"
)

// NewPlanner creates an LLM agent that decomposes a research topic into sub-questions.
func NewPlanner(m model.LLM) (agent.Agent, error) {
	return llmagent.New(llmagent.Config{
		Name:        "planner",
		Model:       m,
		Description: "Decomposes a research topic into 5-8 specific, searchable sub-questions.",
		Instruction: prompts.PlannerInstruction,
	})
}
