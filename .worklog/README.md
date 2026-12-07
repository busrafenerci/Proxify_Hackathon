# Work log

| | |
|---|---|
| Stack | Go |
| Interface | Server-rendered web UI |
| Coding agent | Codex (GPT-6.2 Sol) |
| Product LLM | Qwen2.5 Instruct locally via llama.cpp, or a compatible endpoint |
| Extensions | CV skill import, adaptive assessment, and multi-language roadmap |

## Decisions

### D1. Graph-based plan with an optional AI coach

- **When** Day 4
- **Area** Architecture
- **Context** The five core capabilities must remain demonstrable when an LLM call fails.
- **Options considered** Generate the entire path with the LLM, or build the route from the official graph and use the coach to adapt the next exercise.
- **Choice** Generate and persist the path in Go. Let the LLM tailor the next task to the developer's experience.
- **Why** The route and completion status remain predictable. A smaller coach request still shows what the model contributes.
- **Agent's role** The participant approved the SkillBridge direction and requested staged development. Codex implemented the graph-based prototype.
- **Commits** `4b04a49`
- **Looking back** A larger product could add more tailored exercises and evaluate how often the suggestions improve the standard tasks.

### D2. Show the transfer from an existing skill

- **When** Day 4
- **Area** Agent and interface
- **Context** The demo needs to show what the coach changes about an exercise.
- **Options considered** Display a free-form coaching note, or show the adapted exercise beside the standard one with a source skill and completion criterion.
- **Choice** Show both exercises and check that the model names a skill present in the profile.
- **Why** Viewers can see how existing experience changes the exercise. Invalid advice follows the same fallback as a provider error.
- **Agent's role** Codex proposed and implemented the transfer example after the participant agreed to continue with it.
- **Commits** `4b04a49`

### D3. Request structured coaching responses

- **When** Day 4
- **Area** Agent integration
- **Context** A real Qwen call reached the local service, but its first answer did not pass the application's response validation.
- **Options considered** Accept free-form advice, or request JSON explicitly and preserve validation.
- **Choice** Send a JSON Schema with allowed skill values and ask the model to use tools from the target stack in the exercise.
- **Why** The interface can show a source skill, the exercise, and its completion check independently. Responses that fail validation still trigger the fallback.
- **Agent's role** Codex reproduced the failure with the real model and refined the request.
- **Commits** Find with `git log --grep="Decision: D3" --oneline`.

### D4. Estimate skill levels from a language assessment

- **When** Day 4
- **Area** Product and agent workflow
- **Context** The participant wanted the product to assess skills through questions rather than ask learners to label their own level.
- **Options considered** Use a fixed bank or generate a short quiz from the chosen language on every request.
- **Choice** Generate three structured questions, reject recent duplicate prompts, shuffle choices, verify the key with a separate model call, and score on the server.
- **Why** Learners can retake the quiz and see the resulting level reflected in the path. The score is a placement estimate.
- **Agent's role** The participant specified the assessment workflow. Codex implemented and tested it.
- **Commits** Find with `git log --grep="Decision: D4" --oneline`.

### D5. Reveal one question at a time and import skills from a CV

- **When** Day 4
- **Area** Assessment and onboarding
- **Context** The participant wanted the next question to depend on the learner's answer and wanted to replace the free-text profile.
- **Options considered** Keep a fixed-length quiz or end the assessment once there is enough evidence. Let users type their experience or extract skill mentions from an optional CV.
- **Choice** Advance when an answer is correct, check a missed foundations question once, and end after a missed intermediate question. Parse text-based PDF or TXT CVs locally and keep detected names as context for the coach.
- **Why** Learners answer at most three questions, and a CV contributes context without assigning a proficiency level.
- **Agent's role** Codex implemented the participant's flow and used synthetic CV content for verification.
- **Commits** Find with `git log --grep="Decision: D5" --oneline`.

### D6. Generate only the current question

- **When** Day 4
- **Area** Assessment performance
- **Context** Learners waited for four questions even though they initially saw one and might never use the other three.
- **Options considered** Generate a batch upfront, or generate and check the first question immediately and resolve the next topic after the learner answers.
- **Choice** Generate on demand. Preserve the current question if generation of a follow-up fails, so the learner can retry without restarting.
- **Why** The model spends time only on questions the learner actually reaches. The answer key is still checked before each question appears.
- **Commits** Find with `git log --grep="Decision: D6" --oneline`.

### D7. Show roadmap progress on a timeline

- **When** Day 4
- **Area** Learning path interface
- **Context** The participant wanted to see their position in the roadmap and scan the tasks one by one.
- **Choice** Show each step on a vertical timeline with short tasks, an estimated duration and a progress state. Place the AI coach and completion action inside the current step.
- **Why** Completing a step visibly advances the current marker and keeps all prerequisites in the same view.
- **Commits** Find with `git log --grep="Decision: D7" --oneline`.

### D8. Use Proxify's navy and indigo accents

- **When** Day 4
- **Area** Visual design
- **Context** The participant wanted a lighter timeline with Proxify's colors.
- **Choice** Use the navy and indigo seen on the Proxify homepage. Keep the content surfaces white or cool gray and reserve indigo for primary actions and the active marker.
- **Why** The current step stands out through a colored marker, a border and a readable status label.
- **Commits** Find with `git log --grep="Decision: D8" --oneline`.

### D9. Combine several skill targets into one roadmap

- **When** Day 4
- **Area** Planning and interface
- **Context** Learners can bring several existing skills and want to develop several others while working toward one project.
- **Choice** Add a searchable multi-select backed by the official skill graph. Show common prerequisites once and explain which steps they precede.
- **Why** The learner sees one current step while completion records remain tied to skills across target changes.
- **Commits** Find with `git log --grep="Decision: D9" --oneline`.

### D10. Switch the roadmap with the language selector

- **When** Day 4
- **Area** Planning and interface
- **Context** Changing the assessment language left the previous language's learning path on screen.
- **Choice** Switch the primary roadmap language as soon as the dropdown changes. Retain the other targets, skill-level estimates and completion records. List all planned languages in the roadmap header.
- **Why** Learners see the selected language's plan immediately and can switch back to their previous progress.
- **Commits** Find with `git log --grep="Decision: D10" --oneline`.

### D11. Keep model calls off the question request path

- **When** Day 4
- **Area** Assessment performance
- **Context** Generating one question still made the learner wait for two model calls.
- **Choice** Prefetch and check AI questions in the background. Use a question with a computed answer when the relevant AI question is still being prepared.
- **Why** A learner can start and advance immediately. The page identifies the source of the question and keeps the adaptive scoring.
- **Commits** Find with `git log --grep="Decision: D11" --oneline`.

### D12. Record experience without a free-text profile

- **When** Day 4
- **Area** Onboarding and delivery
- **Context** The profile must store experience. The participant wanted CV-based onboarding and fewer manual fields.
- **Choice** Keep local CV skill extraction and add an optional structured experience type. Use this context in coaching without assigning a proficiency level.
- **Why** The profile can represent practical experience without storing the CV or requiring personal prose.
- **Commits** Find with `git log --grep="Decision: D12" --oneline`.

### D13. Use six questions with a visible progress counter

- **When** Day 4
- **Area** Assessment
- **Context** The participant wanted more evidence than a three-question quiz and a clear answered count.
- **Choice** Ask six questions in pairs. Advance to the next difficulty after two correct answers in the same pair, otherwise keep the current difficulty.
- **Why** A learner who is ready can explore all three levels, and a learner who needs foundations gets more practice at that level.
- **Commits** Find with `git log --grep="Decision: D13" --oneline`.
