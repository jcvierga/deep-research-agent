# Deep Research Agent

A multi-agent deep research system built with [Google ADK (Agent Development Kit)](https://google.github.io/adk-docs/) for Go. Give it any topic and it produces a comprehensive, sourced research report by decomposing the topic, searching the web iteratively, and synthesizing findings.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [How It Works](#how-it-works)
- [Running Modes](#running-modes)
- [Example Usage](#example-usage)
- [Project Structure](#project-structure)
- [Architecture Deep Dive](#architecture-deep-dive)
- [Configuration](#configuration)
- [Troubleshooting](#troubleshooting)

## Prerequisites

- **Go 1.24+** — [Install Go](https://go.dev/dl/)
- **Google API Key** — Get one free at [Google AI Studio](https://aistudio.google.com/apikey)

## Quick Start

```bash
# 1. Clone the repository
git clone https://github.com/javiergarci/deep-research-agent.git
cd deep-research-agent

# 2. Set your API key
cp .env.example .env
# Edit .env and add your Google API key

# 3. Export the key
export GOOGLE_API_KEY=your-key-here

# 4. Run in console mode
go run .

# Or launch the web UI
go run . web api webui
```

Once running, type your research topic and press Enter. The agent will work through each phase and output the final report.

## How It Works

The agent runs a **4-stage sequential pipeline**:

```
Your topic
    |
    v
[1. Planner]         Breaks your topic into 5-8 specific sub-questions
    |
    v
[2. State Bridge]    Parses the plan and sets up tracking state
    |
    v
[3. Researcher]      Loops through each sub-question:
    |                   - Checks which questions remain
    |                   - Searches the web via Google Search
    |                   - Saves findings to state
    |                 (repeats until all questions answered, max 10 iterations)
    |
    v
[4. Synthesizer]     Reads all findings and writes a structured markdown report
    |
    v
Final Report
```

Each stage is a separate agent with its own focused prompt, making the system more reliable than a single monolithic agent.

## Running Modes

### Console Mode (default)

Interactive terminal session — type a topic and see results stream in real time.

```bash
export GOOGLE_API_KEY=your-key
go run .
```

**Tip:** For non-interactive use, pipe input:

```bash
echo "The impact of AI on healthcare in 2026" | go run .
```

> Note: When piping input, stdin closes after the message is sent. The planner and researcher will complete, but the synthesizer may not run because the ADK launcher exits on EOF. For full pipeline execution with piped input, keep stdin open:
>
> ```bash
> (echo "Your topic here"; sleep 300) | go run .
> ```

### Web UI Mode

Launches a browser-based interface at `http://localhost:8080`.

```bash
go run . web api webui
```

This is the recommended way to use the agent — you get a clean chat interface and the full pipeline always completes.

The `web` command requires sublaunchers:
- `api` — starts the ADK REST API server
- `webui` — starts the ADK Web UI frontend
- `a2a` — (optional) starts an A2A JSON-RPC server

### API-Only Mode

Starts only the REST API server without the web frontend.

```bash
go run . web api
```

## Example Usage

### Example 1: Technology Research

```
> The current state of quantum computing in 2026
```

**What happens:**
1. Planner generates sub-questions like:
   - "What are the leading quantum hardware architectures and qubit counts?"
   - "Which industries are adopting quantum computing?"
   - "What are the primary technical barriers?"
   - ...and 4-5 more
2. Researcher searches the web for each sub-question using Google Search grounding
3. Synthesizer produces a ~3000 word report with Executive Summary, Detailed Findings, Key Takeaways, and Sources

### Example 2: Market Analysis

```
> Competitive landscape of electric vehicle charging networks in North America
```

### Example 3: Scientific Topic

```
> Recent breakthroughs in CRISPR gene editing therapy for genetic diseases
```

### Example 4: Policy Research

```
> Global regulatory approaches to artificial intelligence safety
```

The agent works best with topics that are:
- **Broad enough** to decompose into multiple angles (avoid yes/no questions)
- **Factual in nature** (the agent searches the web — it excels at current events, technology, markets, science)
- **Specific enough** to produce actionable results (prefer "AI regulation in the EU 2025-2026" over just "AI")

## Project Structure

```
deep-research-agent/
├── main.go                    # Entry point: model init, pipeline, launcher
├── go.mod                     # Go module with ADK + GenAI dependencies
├── .env.example               # Template for API key
├── agents/
│   ├── pipeline.go            # Sequential pipeline + state bridge agent
│   ├── planner.go             # Topic decomposition LLM agent
│   ├── researcher.go          # Loop agent: progress check → search → save
│   └── synthesizer.go         # Report generation LLM agent
├── tools/
│   ├── save_findings.go       # Persists research findings to session state
│   └── check_progress.go      # Reports remaining sub-questions
└── prompts/
    ├── planner.go             # Planner system instruction
    ├── researcher.go          # Researcher + saver system instructions
    └── synthesizer.go         # Synthesizer system instruction
```

## Architecture Deep Dive

### Agent Hierarchy

```
deep_research_pipeline (SequentialAgent)
├── planner (LlmAgent)                           # Gemini 2.5 Flash, no tools
├── state_bridge (Custom Agent)                   # Parses JSON → session state
├── researcher_loop (Custom Wrapper Agent)        # Strips Escalate events
│   └── inner_research_loop (LoopAgent, max=10)
│       └── research_iteration (SequentialAgent)
│           ├── progress_checker (Custom Agent)   # Picks next question or escalates
│           ├── web_searcher (LlmAgent)           # GoogleSearch grounding only
│           └── findings_saver (LlmAgent)         # save_findings function tool
└── synthesizer (LlmAgent)                        # Reads state, writes report
```

### Why Separate Search and Save Agents?

Google's `GoogleSearch` grounding tool **cannot be combined with function calling tools** in the same agent. The Gemini API returns an error: *"Tool use with function calling is unsupported by the model."*

The solution: split into two agents per iteration:
- `web_searcher` — uses only `GoogleSearch` (grounding tool)
- `findings_saver` — uses only `save_findings` (function tool)

### The Escalation Wrapper Pattern

The inner research loop uses `Escalate: true` to exit early when all questions are answered. However, in ADK, `SequentialAgent` is implemented as a `LoopAgent` with `MaxIterations: 1` — so escalation from a child propagates up and **kills the entire pipeline**, skipping the synthesizer.

The fix is a **wrapper custom agent** (`researcher_loop`) that:
1. Runs the inner loop normally
2. Catches events with `Escalate: true`
3. Strips the flag before yielding them upstream
4. The outer pipeline continues to the synthesizer

### Session State Flow

| Key | Set By | Read By | Content |
|-----|--------|---------|---------|
| `sub_questions` | State Bridge | Progress Checker, Web Searcher | JSON array of sub-questions |
| `findings` | Findings Saver | Progress Checker, Synthesizer | JSON array of `{question, answer, sources}` |
| `topic_summary` | State Bridge | Synthesizer | Original user topic string |
| `current_question` | Progress Checker | Web Searcher, Findings Saver | Current sub-question being researched |

### Prompt Templating

The ADK supports `{variable}` syntax in instructions that resolves from session state. The synthesizer uses this to inject findings:

```
The research topic is: {topic_summary}
The research findings collected so far are: {findings}
```

## Configuration

### Changing the Model

Edit `main.go` line 26 to use a different Gemini model:

```go
model, err := gemini.NewModel(ctx, "gemini-2.5-pro", &genai.ClientConfig{
```

Available models: `gemini-2.5-flash` (default, fast/cheap), `gemini-2.5-pro` (more capable, slower).

### Adjusting Research Depth

Edit `agents/researcher.go` line 154 to change the max loop iterations:

```go
innerLoop, err := loopagent.New(loopagent.Config{
    MaxIterations: 15,  // Increase for more thorough research
```

### Adjusting Number of Sub-Questions

Edit `prompts/planner.go` to change the range (default is 5-8):

```go
const PlannerInstruction = `...produce exactly 3 to 5 sub-questions...`
```

### Finding Size Limit

Edit `tools/save_findings.go` line 30 to change the per-finding character limit:

```go
if len(answer) > 4000 {  // Increase from 2000
    answer = answer[:4000] + "... [truncated]"
}
```

## Troubleshooting

### "GOOGLE_API_KEY environment variable is required"

Make sure the key is exported in your shell:

```bash
export GOOGLE_API_KEY=your-key-here
```

### "Tool use with function calling is unsupported by the model"

This means GoogleSearch and function tools are being used in the same agent. This shouldn't happen with the current architecture, but if you modify the code, ensure these are in separate agents.

### Synthesizer doesn't produce output (console mode with piped input)

When piping input (`echo "topic" | go run .`), stdin closes immediately, and the ADK launcher exits before the synthesizer runs. Use:

```bash
(echo "Your topic"; sleep 300) | go run .
```

Or use the web UI (`go run . web api webui`) which doesn't have this limitation.

### "Error 503: The service is currently unavailable"

Gemini API rate limit or temporary outage. The agent will retry on the next loop iteration. If persistent, wait a minute and try again.

### Research takes too long

The agent makes 3 LLM calls per sub-question (search + save + progress check). With 7 sub-questions, that's ~21 API calls. Reduce the number of sub-questions in the planner prompt or use `gemini-2.5-flash` (the default) for faster responses.
