# SkillBridge

SkillBridge turns a developer's experience and project goal into an ordered learning path. The sample profile takes a Python and SQL developer through building a CSV validation service in Go.

## Run locally

Install Go 1.23 or later. Run `go run .` from this directory and open http://127.0.0.1:8080. No external Go packages are required. Run `go test ./...` to verify planning against the official graph.

This prototype keeps one local profile in `profile.json`. Use **Find skills in goal** to match terms from your goal against the official Proxify graph. Edit skill levels and target skills in the form, then save. The graph supplies prerequisites. When you change the targets, existing completion records for the same skills stay available.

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
| 0:00–0:35 | Show the sample profile, its CSV validation goal, and the missing skills. Point out that the graph adds API before REST API. |
| 0:35–1:30 | Show the ordered path and time estimate. Click **Adapt with AI coach**. Compare the standard exercise with the personalized exercise, its source skill, and its completion criterion. |
| 1:30–2:15 | Mark the first step complete. Add Docker to the targets and show the saved completion and the next step. |
| 2:15–2:50 | In a separately prepared instance with an unreachable provider, click the coach button. Show the fallback message and the usable standard exercise. |

For the hero example, the sample profile mentions a pytest case for a blank CSV field. An illustrative adaptation would port that case to a Go table-driven test and verify that the reported error contains the row number. Show the actual provider response in the recording.
