# SkillBridge

SkillBridge turns a developer's experience and project goal into an ordered learning path. The sample profile takes a Python and SQL developer through building a CSV validation service in Go.

## Run locally

Install Go 1.23 or later. Run `go run .` from this directory and open http://127.0.0.1:8080. No external Go packages are required. Run `go test ./...` to verify planning against the official graph.

This prototype keeps one local profile in `profile.json`. Use **Find skills in goal** to match terms from your goal against the official Proxify graph. Edit skill levels and target skills in the form, then save. The graph supplies prerequisites. When you change the targets, existing completion records for the same skills stay available.

## Configure the AI coach

Set `SKILLBRIDGE_LLM_URL` to your provider's full OpenAI-compatible Chat Completions endpoint and `SKILLBRIDGE_LLM_MODEL` to its model name. Set `SKILLBRIDGE_LLM_KEY` when the provider requires a token. Click **Adapt with AI coach** to send the profile and next step to that configured provider and get a tailored exercise. An unavailable provider leaves the standard exercise and progress controls usable.

## Demo outline

| Time | On screen |
|---|---|
| 0:00–0:35 | Show the sample profile, its CSV validation goal, and the missing skills. Point out that the graph adds API before REST API. |
| 0:35–1:30 | Show the ordered path and time estimate. Click **Adapt with AI coach**. Compare the standard exercise with the personalized exercise, its source skill, and its completion criterion. |
| 1:30–2:15 | Mark the first step complete. Add Docker to the targets and show the saved completion and the next step. |
| 2:15–2:50 | In a separately prepared instance with an unreachable provider, click the coach button. Show the fallback message and the usable standard exercise. |

For the hero example, the sample profile mentions a pytest case for a blank CSV field. An illustrative adaptation would port that case to a Go table-driven test and verify that the reported error contains the row number. Show the actual provider response in the recording.
