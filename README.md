# SkillBridge

SkillBridge estimates a developer's starting level from an AI-generated assessment and turns the result, experience, and project goal into an ordered learning path. The sample goal is a CSV validation service in Go.

## Run locally

Install Go 1.23 or later. Run `go run .` from this directory and open http://127.0.0.1:8080. Go fetches the pinned PDF text reader on the first build. Run `go test ./...` to verify planning, adaptive placement, and CV parsing.

This prototype keeps one local profile in `profile.json`. Select a language and answer eight questions, one at a time. A correct foundations pair unlocks intermediate questions. The intermediate level requires at least four intermediate questions and 75% correct at that difficulty. Advanced requires a correct advanced pair. Go intermediate and advanced questions ask learners to write the values produced by code that tests Go-specific concepts. The server prepares and cross-checks AI questions in the background for other assessment questions. Custom languages need a configured provider. Results from earlier versions remain in the profile and display a retake prompt.

You can import a text-based PDF or UTF-8 TXT CV (up to 4 MB). The server extracts text locally, matches it against the Proxify skill graph, and keeps only detected skill names. Scanned PDFs require OCR before import. The profile can also store an optional experience type, such as coursework, personal projects or professional work. Only assessment answers set a skill level. **Programming language** sets the assessment language and the main language in the roadmap. Use **Add custom language** to register another language. **Additional target skills** adds frameworks, tools, or other languages alongside the main one. The roadmap lists shared prerequisites once and keeps completion records when the plan changes.

In **What are you building?**, describe a project and request a stack recommendation. The configured model proposes a main language, relevant skills from the graph, and a target level for the project. Review and edit these suggestions before applying them. If the provider is unavailable, you can save the description and add any skills explicitly recognized in it.

The first assessment sets a default target of one level up when no goal is set for that language. You can set a different **Target level** on the learning path. For a larger gap, the roadmap lists the remaining milestones and gives you a learning path at your current level. Finish its tasks to unlock **Retake assessment** at the bottom. An updated level changes the language exercise and its time estimate, and completions for other skills and earlier levels stay saved. **Target reached** means the latest assessment meets your goal.

The SQL assessment uses eight query-writing tasks in increasing difficulty. It starts with filtering and sorting, continues with joins, grouping, and subqueries, and finishes with ranking and monthly trends. Evaluation runs read-only queries against isolated in-memory SQLite databases with different synthetic data. Equivalent queries pass when their result rows match, including ordering where the task requires it.

Set **Finish by** and **Study minutes per week** above the timeline. The two-month target and 120-minute weekly budget are editable defaults. The timeline assigns unfinished steps to rolling weeks, allows a step to span weeks, and flags work that falls beyond the target date.

## Configure the AI coach

Set `SKILLBRIDGE_LLM_URL` to your provider's full OpenAI-compatible Chat Completions endpoint and `SKILLBRIDGE_LLM_MODEL` to its model name. Use a provider that supports JSON Schema structured outputs. Set `SKILLBRIDGE_LLM_KEY` when the provider requires a token. **Suggest a language and skills** sends the project description and skill catalog to the provider. **Get an AI exercise** sends the project, skill profile, and current roadmap step. The exercise appears next to the standard exercise. Click **Show worked example** to see a sample input and solution step. The expected result appears when a separate model check confirms it follows from the input and approach. The standard exercise and progress controls remain usable when the provider is unavailable.

For a local model, run the [llama.cpp server](https://github.com/ggml-org/llama.cpp) with a [Qwen2.5 Instruct GGUF](https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF) file. For example, after downloading both, use PowerShell in the project directory:

```powershell
# First terminal. Replace the executable and model paths with your local paths.
llama-server -m model.gguf --host 127.0.0.1 --port 8081 --alias qwen --api-key skillbridge-local

# Second terminal.
$env:SKILLBRIDGE_LLM_URL = 'http://127.0.0.1:8081/v1/chat/completions'
$env:SKILLBRIDGE_LLM_MODEL = 'qwen'
$env:SKILLBRIDGE_LLM_KEY = 'skillbridge-local'
go run .
```

## Demo outline

| Time | On screen |
|---|---|
| 0:00–0:45 | Import a synthetic CV and show detected skills. Select Golang and generate the assessment. |
| 0:45–1:30 | Answer the foundations question and show how the next question replaces it. Show the saved level and how it changes the path. |
| 1:30–2:15 | Ask the coach to adapt the next exercise. Mark the first step complete and show the next step. |
| 2:15–2:50 | With the provider unavailable, request an assessment. Show that the saved level, plan, and progress remain available. |

For the hero example, import a synthetic CV that mentions Python and SQL, then show the actual coach response for the default Go CSV validation goal.
