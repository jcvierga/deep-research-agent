package agents

import (
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"

	"github.com/javiergarci/deep-research-agent/prompts"
)

// NewSynthesizer creates an LLM agent that reads research findings from session state
// and produces a comprehensive markdown report.
func NewSynthesizer(m model.LLM) (agent.Agent, error) {
	return llmagent.New(llmagent.Config{
		Name:  "synthesizer",
		Model: m,
		Description: "Synthesizes research findings into a comprehensive, well-structured markdown report.",
		Instruction: prompts.SynthesizerInstruction + `

The research topic is: {topic_summary}

The research findings collected so far are:
{findings}`,
	})
}
