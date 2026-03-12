# Deep Research Agent

A multi-agent research pipeline built with Google ADK for Go.

## Architecture

Sequential pipeline: Planner -> State Bridge -> Researcher Loop -> Synthesizer

- **Planner**: Decomposes research topic into 5-8 sub-questions (JSON output)
- **State Bridge**: Custom agent that parses planner JSON into session state
- **Researcher**: LLM agent in a loop (max 10 iterations) with GoogleSearch + custom tools
- **Synthesizer**: Reads all findings from state and produces a markdown report

## Running

```bash
export GOOGLE_API_KEY=...
go run . web api webui   # Web UI at localhost:8080
go run .                 # Console mode
```

## Project structure

- `main.go` — Entry point: model init, pipeline creation, launcher
- `agents/` — Agent definitions (planner, researcher, synthesizer, pipeline)
- `tools/` — Custom function tools (save_findings, check_progress)
- `prompts/` — System instructions for each agent

## State keys

All state keys are constants in `agents/pipeline.go`:
- `sub_questions` — JSON array of sub-questions from planner
- `findings` — JSON array of research findings
- `topic_summary` — Original topic string

## Dependencies

- `google.golang.org/adk` — Google Agent Development Kit
- `google.golang.org/genai` — Google GenAI SDK
