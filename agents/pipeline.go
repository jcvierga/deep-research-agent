package agents

import (
	"encoding/json"
	"fmt"
	"iter"
	"regexp"
	"strings"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/workflowagents/sequentialagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/session"
	"google.golang.org/genai"
)

// State key constants to prevent typos/collisions.
const (
	StateKeySubQuestions = "sub_questions"
	StateKeyFindings     = "findings"
	StateKeyTopicSummary = "topic_summary"
)

// plannerOutput is the expected JSON structure from the planner agent.
type plannerOutput struct {
	SubQuestions []string `json:"sub_questions"`
}

// stateBridgeRun parses the planner's JSON output from conversation history
// and writes structured data to session state for downstream agents.
func stateBridgeRun(ctx agent.InvocationContext) iter.Seq2[*session.Event, error] {
	return func(yield func(*session.Event, error) bool) {
		sess := ctx.Session()

		// Extract the planner's text output from the most recent events
		var plannerText string
		for event := range sess.Events().All() {
			if event.Author == "planner" && event.Content != nil {
				for _, part := range event.Content.Parts {
					if part.Text != "" {
						plannerText = part.Text
					}
				}
			}
		}

		if plannerText == "" {
			yield(nil, fmt.Errorf("state_bridge failed: no planner output found in session events"))
			return
		}

		// Extract the original user topic from the first user message
		var topic string
		for event := range sess.Events().All() {
			if event.Content != nil && event.Content.Role == "user" {
				for _, part := range event.Content.Parts {
					if part.Text != "" {
						topic = part.Text
						break
					}
				}
				if topic != "" {
					break
				}
			}
		}

		// Parse JSON — handle markdown fences if present
		jsonStr := extractJSON(plannerText)

		var output plannerOutput
		if err := json.Unmarshal([]byte(jsonStr), &output); err != nil {
			// Retry: try to clean common issues
			cleaned := cleanJSON(jsonStr)
			if err2 := json.Unmarshal([]byte(cleaned), &output); err2 != nil {
				yield(nil, fmt.Errorf("state_bridge failed: could not parse planner JSON: %v (raw: %s)", err, plannerText))
				return
			}
		}

		if len(output.SubQuestions) == 0 {
			yield(nil, fmt.Errorf("state_bridge failed: planner produced zero sub-questions"))
			return
		}

		// Write to session state
		sqData, _ := json.Marshal(output.SubQuestions)
		if err := sess.State().Set(StateKeySubQuestions, string(sqData)); err != nil {
			yield(nil, fmt.Errorf("state_bridge failed: could not set sub_questions: %v", err))
			return
		}

		if topic != "" {
			if err := sess.State().Set(StateKeyTopicSummary, topic); err != nil {
				yield(nil, fmt.Errorf("state_bridge failed: could not set topic_summary: %v", err))
				return
			}
		}

		// Initialize empty findings
		if err := sess.State().Set(StateKeyFindings, "[]"); err != nil {
			yield(nil, fmt.Errorf("state_bridge failed: could not init findings: %v", err))
			return
		}

		// Yield a status event
		statusMsg := fmt.Sprintf("Research plan ready: %d sub-questions identified.\n", len(output.SubQuestions))
		for i, q := range output.SubQuestions {
			statusMsg += fmt.Sprintf("%d. %s\n", i+1, q)
		}

		yield(&session.Event{
			Author: "state_bridge",
			LLMResponse: model.LLMResponse{
				Content: &genai.Content{
					Parts: []*genai.Part{{Text: statusMsg}},
					Role:  "model",
				},
			},
		}, nil)
	}
}

// extractJSON pulls a JSON object from text that may contain markdown fences.
func extractJSON(text string) string {
	// Try to find JSON within markdown code fences
	re := regexp.MustCompile("(?s)```(?:json)?\\s*\\n?(\\{.*?\\})\\s*\\n?```")
	matches := re.FindStringSubmatch(text)
	if len(matches) > 1 {
		return matches[1]
	}

	// Try to find a bare JSON object
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start >= 0 && end > start {
		return text[start : end+1]
	}

	return text
}

// cleanJSON attempts to fix common JSON issues.
func cleanJSON(text string) string {
	// Remove trailing commas before closing brackets
	re := regexp.MustCompile(`,\s*([}\]])`)
	return re.ReplaceAllString(text, "$1")
}

// NewPipeline creates the complete sequential research pipeline.
func NewPipeline(m model.LLM) (agent.Agent, error) {
	planner, err := NewPlanner(m)
	if err != nil {
		return nil, fmt.Errorf("creating planner: %w", err)
	}

	stateBridge, err := agent.New(agent.Config{
		Name:        "state_bridge",
		Description: "Parses planner JSON output and populates session state with sub-questions.",
		Run:         stateBridgeRun,
	})
	if err != nil {
		return nil, fmt.Errorf("creating state bridge: %w", err)
	}

	researcherLoop, err := NewResearcherLoop(m)
	if err != nil {
		return nil, fmt.Errorf("creating researcher: %w", err)
	}

	synthesizer, err := NewSynthesizer(m)
	if err != nil {
		return nil, fmt.Errorf("creating synthesizer: %w", err)
	}

	pipeline, err := sequentialagent.New(sequentialagent.Config{
		AgentConfig: agent.Config{
			Name:        "deep_research_pipeline",
			Description: "A deep research agent that decomposes topics, searches the web, and synthesizes findings into a comprehensive report.",
			SubAgents:   []agent.Agent{planner, stateBridge, researcherLoop, synthesizer},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("creating pipeline: %w", err)
	}

	return pipeline, nil
}
