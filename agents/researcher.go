package agents

import (
	"encoding/json"
	"fmt"
	"iter"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/agent/workflowagents/loopagent"
	"google.golang.org/adk/agent/workflowagents/sequentialagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/session"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
	"google.golang.org/genai"

	"github.com/javiergarci/deep-research-agent/prompts"
	researchtools "github.com/javiergarci/deep-research-agent/tools"
)

// progressCheckerRun determines the next unanswered sub-question and writes it
// to state. If all are done, it signals completion via Escalate (caught by the
// inner loop only — see researchWrapperRun).
func progressCheckerRun(ctx agent.InvocationContext) iter.Seq2[*session.Event, error] {
	return func(yield func(*session.Event, error) bool) {
		sess := ctx.Session()

		var subQuestions []string
		sqRaw, err := sess.State().Get(StateKeySubQuestions)
		if err == nil && sqRaw != nil {
			if str, ok := sqRaw.(string); ok {
				_ = json.Unmarshal([]byte(str), &subQuestions)
			}
		}

		if len(subQuestions) == 0 {
			yield(&session.Event{
				Author: "progress_checker",
				LLMResponse: model.LLMResponse{
					Content: &genai.Content{
						Parts: []*genai.Part{{Text: "ALL_RESEARCH_COMPLETE"}},
						Role:  "model",
					},
				},
				Actions: session.EventActions{Escalate: true},
			}, nil)
			return
		}

		var findings []researchtools.Finding
		findingsRaw, err := sess.State().Get(StateKeyFindings)
		if err == nil && findingsRaw != nil {
			if str, ok := findingsRaw.(string); ok {
				_ = json.Unmarshal([]byte(str), &findings)
			}
		}

		answered := make(map[string]bool)
		for _, f := range findings {
			answered[f.Question] = true
		}

		var nextQuestion string
		for _, q := range subQuestions {
			if !answered[q] {
				nextQuestion = q
				break
			}
		}

		if nextQuestion == "" {
			yield(&session.Event{
				Author: "progress_checker",
				LLMResponse: model.LLMResponse{
					Content: &genai.Content{
						Parts: []*genai.Part{{Text: fmt.Sprintf("ALL_RESEARCH_COMPLETE — %d/%d questions answered.", len(findings), len(subQuestions))}},
						Role:  "model",
					},
				},
				Actions: session.EventActions{Escalate: true},
			}, nil)
			return
		}

		if err := sess.State().Set("current_question", nextQuestion); err != nil {
			yield(nil, fmt.Errorf("progress_checker: failed to set current_question: %w", err))
			return
		}

		remaining := len(subQuestions) - len(findings)
		yield(&session.Event{
			Author: "progress_checker",
			LLMResponse: model.LLMResponse{
				Content: &genai.Content{
					Parts: []*genai.Part{{Text: fmt.Sprintf("Researching (%d remaining): %s", remaining, nextQuestion)}},
					Role:  "model",
				},
			},
		}, nil)
	}
}

// NewResearcherLoop creates the researcher loop wrapped in a custom agent
// that prevents Escalate events from propagating to the outer pipeline.
func NewResearcherLoop(m model.LLM) (agent.Agent, error) {
	progressChecker, err := agent.New(agent.Config{
		Name:        "progress_checker",
		Description: "Checks which sub-questions remain and picks the next one to research.",
		Run:         progressCheckerRun,
	})
	if err != nil {
		return nil, fmt.Errorf("creating progress checker: %w", err)
	}

	webSearcher, err := llmagent.New(llmagent.Config{
		Name:        "web_searcher",
		Model:       m,
		Description: "Searches the web for information about the current research sub-question.",
		Instruction: prompts.ResearcherSearchInstruction,
		Tools:       []tool.Tool{geminitool.GoogleSearch{}},
	})
	if err != nil {
		return nil, fmt.Errorf("creating web searcher: %w", err)
	}

	saveFindingsTool, err := researchtools.NewSaveFindingsTool()
	if err != nil {
		return nil, fmt.Errorf("creating save_findings tool: %w", err)
	}

	findingsSaver, err := llmagent.New(llmagent.Config{
		Name:        "findings_saver",
		Model:       m,
		Description: "Saves the search results from the web searcher to session state.",
		Instruction: prompts.ResearcherSaveInstruction,
		Tools:       []tool.Tool{saveFindingsTool},
	})
	if err != nil {
		return nil, fmt.Errorf("creating findings saver: %w", err)
	}

	iterationStep, err := sequentialagent.New(sequentialagent.Config{
		AgentConfig: agent.Config{
			Name:        "research_iteration",
			Description: "One iteration of research: check progress, search web, save findings.",
			SubAgents:   []agent.Agent{progressChecker, webSearcher, findingsSaver},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("creating research iteration: %w", err)
	}

	innerLoop, err := loopagent.New(loopagent.Config{
		MaxIterations: 10,
		AgentConfig: agent.Config{
			Name:        "inner_research_loop",
			Description: "Iterates through sub-questions until all are answered or max iterations reached.",
			SubAgents:   []agent.Agent{iterationStep},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("creating inner research loop: %w", err)
	}

	// Wrapper agent that runs the inner loop but strips Escalate from events,
	// preventing the escalation from killing the outer sequential pipeline.
	wrapper, err := agent.New(agent.Config{
		Name:        "researcher_loop",
		Description: "Researches all sub-questions via web search, then yields control to the next pipeline step.",
		SubAgents:   []agent.Agent{innerLoop},
		Run: func(ctx agent.InvocationContext) iter.Seq2[*session.Event, error] {
			return func(yield func(*session.Event, error) bool) {
				for event, err := range innerLoop.Run(ctx) {
					if event != nil && event.Actions.Escalate {
						// Strip escalate so it doesn't propagate to the outer pipeline
						cleaned := *event
						cleaned.Actions.Escalate = false
						if !yield(&cleaned, err) {
							return
						}
						continue
					}
					if !yield(event, err) {
						return
					}
				}
			}
		},
	})
	if err != nil {
		return nil, fmt.Errorf("creating researcher wrapper: %w", err)
	}

	return wrapper, nil
}
