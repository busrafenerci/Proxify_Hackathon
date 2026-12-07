# Work log

| | |
|---|---|
| Stack | Go |
| Interface | Server-rendered web UI |
| Coding agent | Codex |
| Product LLM | Configurable OpenAI-compatible endpoint |
| Extensions | None yet |

## Decisions

### D1. Graph-based plan with an optional AI coach

- **When** Day 4
- **Area** Architecture
- **Context** The five core capabilities must remain demonstrable when an LLM call fails.
- **Options considered** Generate the entire path with the LLM, or build the route from the official graph and use the coach to adapt the next exercise.
- **Choice** Generate and persist the path in Go. Let the LLM tailor the next task to the developer's experience.
- **Why** The route and completion status remain predictable. A smaller coach request still shows what the model contributes.
- **Agent's role** The participant approved the SkillBridge direction and requested staged development. Codex implemented the graph-based prototype.
- **Commits** Find with `git log --grep="Decision: D1" --oneline`.
- **Looking back** A larger product could add more tailored exercises and evaluate how often the suggestions improve the standard tasks.

### D2. Show the transfer from an existing skill

- **When** Day 4
- **Area** Agent and interface
- **Context** The demo needs to show what the coach changes about an exercise.
- **Options considered** Display a free-form coaching note, or show the adapted exercise beside the standard one with a source skill and completion criterion.
- **Choice** Show both exercises and check that the model names a skill present in the profile.
- **Why** Viewers can see how existing experience changes the exercise. Invalid advice follows the same fallback as a provider error.
- **Agent's role** Codex proposed and implemented the transfer example after the participant agreed to continue with it.
- **Commits** Find with `git log --grep="Decision: D2" --oneline`.
