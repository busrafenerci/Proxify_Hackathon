# SkillBridge

SkillBridge estimates a developer's starting level from an AI-generated assessment and turns the result, experience, and project goal into an ordered learning path. The sample goal is a CSV validation service in Go.

## Run locally

Install Go 1.23 or later. Run `go run .` from this directory and open http://127.0.0.1:8080. No external Go packages are required. Run `go test ./...` to verify planning against the official graph.

This prototype keeps one local profile in `profile.json`. Select a language and answer three AI-generated questions. Before showing the questions, a separate model call solves them without seeing the proposed answer key. The server discards the set if the two answers disagree. The server uses the resulting placement to set the depth of the corresponding learning step. A short quiz provides a starting estimate. Repeat it to update the estimate. Each request rotates language topics and the server rejects repeats among the last nine question prompts for that language in the running instance.

Use **Find skills in goal** to match terms from your goal against the official Proxify graph. Edit target skills in the form and save. The graph supplies prerequisites. When you change the targets, existing completion records for the same skills stay available.

## Configure the AI coach

Set `SKILLBRIDGE_LLM_URL` to your provider's full OpenAI-compatible Chat Completions endpoint and `SKILLBRIDGE_LLM_MODEL` to its model name. Use a provider that supports JSON Schema structured outputs. Set `SKILLBRIDGE_LLM_KEY` when the provider requires a token. Click **Adapt with AI coach** to send the profile and next step to that configured provider and get a tailored exercise. An unavailable provider leaves the standard exercise and progress controls usable.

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
| 0:00–0:45 | Select Golang and generate questions. Answer them and show how the estimated level updates the path. |
| 0:45–1:30 | Generate another set and show that the questions change. Point out that the graph adds API before REST API. |
| 1:30–2:15 | Show the ordered path. Mark the first step complete, add Docker to the targets, and show the saved completion and next step. |
| 2:15–2:50 | With the provider unavailable, request an assessment. Show that the saved level, plan, and progress remain available. |

For the hero example, the sample profile mentions a pytest case for a blank CSV field. An illustrative adaptation would port that case to a Go table-driven test and verify that the reported error contains the row number. Show the actual provider response in the recording.
