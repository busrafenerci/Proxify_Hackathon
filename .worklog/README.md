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
- **Commits** `f2aa0b8`, `0ae3c63`

### D4. Estimate skill levels from a language assessment

- **When** Day 4
- **Area** Product and agent workflow
- **Context** The participant wanted the product to assess skills through questions rather than ask learners to label their own level.
- **Options considered** Use a fixed bank or generate a short quiz from the chosen language on every request.
- **Choice** Generate three structured questions, reject recent duplicate prompts, shuffle choices, verify the key with a separate model call, and score on the server.
- **Why** Learners can retake the quiz and see the resulting level reflected in the path. The score is a placement estimate.
- **Agent's role** The participant specified the assessment workflow. Codex implemented and tested it.
- **Commits** `265ba30`, `b1201d8`, `9bd99f2`, `554f0d8`, `baf19f1`, `92fc523`, `e4d44cd`

### D5. Reveal one question at a time and import skills from a CV

- **When** Day 4
- **Area** Assessment and onboarding
- **Context** The participant wanted the next question to depend on the learner's answer and wanted to replace the free-text profile.
- **Options considered** Keep a fixed-length quiz or end the assessment once there is enough evidence. Let users type their experience or extract skill mentions from an optional CV.
- **Choice** Advance when an answer is correct, check a missed foundations question once, and end after a missed intermediate question. Parse text-based PDF or TXT CVs locally and keep detected names as context for the coach.
- **Why** Learners answer at most three questions, and a CV contributes context without assigning a proficiency level.
- **Agent's role** Codex implemented the participant's flow and used synthetic CV content for verification.
- **Commits** `0a4ee2e`

### D6. Generate only the current question

- **When** Day 4
- **Area** Assessment performance
- **Context** Learners waited for four questions even though they initially saw one and might never use the other three.
- **Options considered** Generate a batch upfront, or generate and check the first question immediately and resolve the next topic after the learner answers.
- **Choice** Generate on demand. Preserve the current question if generation of a follow-up fails, so the learner can retry without restarting.
- **Why** The model spends time only on questions the learner actually reaches. The answer key is still checked before each question appears.
- **Commits** `996d389`, `47338e0`

### D7. Show roadmap progress on a timeline

- **When** Day 4
- **Area** Learning path interface
- **Context** The participant wanted to see their position in the roadmap and scan the tasks one by one.
- **Choice** Show each step on a vertical timeline with short tasks, an estimated duration and a progress state. Place the AI coach and completion action inside the current step.
- **Why** Completing a step visibly advances the current marker and keeps all prerequisites in the same view.
- **Commits** `b85903d`, `23e5092`

### D8. Use Proxify's navy and indigo accents

- **When** Day 4
- **Area** Visual design
- **Context** The participant wanted a lighter timeline with Proxify's colors.
- **Choice** Use the navy and indigo seen on the Proxify homepage. Keep the content surfaces white or cool gray and reserve indigo for primary actions and the active marker.
- **Why** The current step stands out through a colored marker, a border and a readable status label.
- **Commits** `194c650`

### D9. Combine several skill targets into one roadmap

- **When** Day 4
- **Area** Planning and interface
- **Context** Learners can bring several existing skills and want to develop several others while working toward one project.
- **Choice** Add a searchable multi-select backed by the official skill graph. Show common prerequisites once and explain which steps they precede.
- **Why** The learner sees one current step while completion records remain tied to skills across target changes.
- **Commits** `6c2b93e`

### D10. Switch the roadmap with the language selector

- **When** Day 4
- **Area** Planning and interface
- **Context** Changing the assessment language left the previous language's learning path on screen.
- **Choice** Switch the primary roadmap language as soon as the dropdown changes. Retain the other targets, skill-level estimates and completion records. List all planned languages in the roadmap header.
- **Why** Learners see the selected language's plan immediately and can switch back to their previous progress.
- **Commits** `562e89f`

### D11. Keep model calls off the question request path

- **When** Day 4
- **Area** Assessment performance
- **Context** Generating one question still made the learner wait for two model calls.
- **Choice** Prefetch and check AI questions in the background. Use a question with a computed answer when the relevant AI question is still being prepared.
- **Why** A learner can start and advance immediately. The page identifies the source of the question and keeps the adaptive scoring.
- **Commits** `b6ca146`

### D12. Record experience without a free-text profile

- **When** Day 4
- **Area** Onboarding and delivery
- **Context** The profile must store experience. The participant wanted CV-based onboarding and fewer manual fields.
- **Choice** Keep local CV skill extraction and add an optional structured experience type. Use this context in coaching without assigning a proficiency level.
- **Why** The profile can represent practical experience without storing the CV or requiring personal prose.
- **Commits** `97c3093`

### D13. Use six questions with a visible progress counter

- **When** Day 4
- **Area** Assessment
- **Context** The participant wanted more evidence than a three-question quiz and a clear answered count.
- **Choice** Ask six questions in pairs. Advance to the next difficulty after two correct answers in the same pair, otherwise keep the current difficulty.
- **Why** A learner who is ready can explore all three levels, and a learner who needs foundations gets more practice at that level.
- **Commits** `97c3093`

### D14. Schedule the remaining roadmap around a time budget

- **When** Day 4
- **Area** Learning path and progress
- **Context** The participant wanted plans that fit a deadline such as the next two months.
- **Choice** Put an editable target date and weekly study budget above the timeline. Allocate unfinished steps to weeks in roadmap order and flag work beyond the target.
- **Why** Learners can see the feasibility of a plan while keeping their completed steps and chosen goals.
- **Commits** `4ca0733`

### D15. Show the shared programming language above both panels

- **When** Day 4
- **Area** Assessment and learning path
- **Context** The assessment panel held a setting that also changes the learning path. The CV input displayed browser-localized control text in an English interface.
- **Choice** Place the language selector above both panels and label its scope. Display English text for the CV control while keeping the native file picker.
- **Why** Both panels visibly share the active language, and the CV control matches the surrounding interface.

### D16. Start the learning path from a project description

- **When** Day 4
- **Area** Project guidance, assessment, and coaching
- **Context** The participant wanted custom assessment languages, clearer target skills, and concrete guidance from a free-text project idea.
- **Choice** Let learners register a main language and add separate target skills. Show AI language and skill recommendations for review before applying them. Put a personalized exercise and success criteria beside the current standard exercise.
- **Why** The learner controls what goes into the plan and can see what the coach contributes at the current step.

### D17. Reveal a worked example inside the AI exercise

- **When** Day 4
- **Area** Coaching
- **Context** The participant wanted a clickable way to see an exercise example or result.
- **Choice** Generate a small example alongside the exercise and put it in a collapsed disclosure. Show the expected result when a separate model check agrees it follows from the example.
- **Why** Learners can try the task first and reveal the example immediately when they want to compare their work.

### D18. Tie proficiency goals to reassessment

- **When** Day 4
- **Area** Assessment and learning path
- **Context** A learner reached intermediate in Go without knowing the language and saw no change in the roadmap. The participant wanted a retake after finishing a path.
- **Choice** Ask eight questions and require repeated evidence at intermediate difficulty. Use short written answers for Go at higher levels. Refresh the language tasks when the measured level changes. Offer reassessment after completion and use its result to check the learner's level goal.
- **Why** The test collects evidence at each level. The learning path can support one level of progress or several project milestones while retaining completed work.

### D19. Measure SQL proficiency with query-writing tasks

- **When** Day 4
- **Area** SQL assessment
- **Context** Arithmetic and output guessing did not measure the ability to write SQL queries.
- **Choice** Ask eight increasingly difficult query tasks and compare submitted results on isolated, read-only synthetic SQLite fixtures.
- **Why** Learners demonstrate filtering, joins, aggregation, subqueries, and window functions by producing the required rows. Equivalent SQL formulations can pass.

### D20. Use progressive multiple choice and reversible completion

- **When** Day 4
- **Area** Assessment and roadmap progress
- **Context** The participant wanted selection-based exams in every language and the ability to reopen completed steps.
- **Choice** Apply the same foundations, intermediate, and advanced sequence to every language. Use four choices per question and add a reversible completion control to finished steps.
- **Why** Learners can demonstrate progressively harder concepts without typing answers and correct a completion without losing work on other steps.

### D21. Shorten assessment items and show the saved study allocation

- **When** Day 4
- **Area** Assessment and scheduling
- **Context** The questions felt too hard, the level goal needed an explanation, and changing weekly minutes could leave the same finish-week label on screen.
- **Choice** Focus questions on shorter, more common language tasks. Let SQL learners choose a missing clause. Explain the level goal and show the new budget and planned minutes by week after saving the schedule.
- **Why** Learners can focus on the programming concept and see how much work fits in the updated study budget.

### D22. Link the finish date to the weekly study budget

- **When** Day 4
- **Area** Scheduling
- **Context** The participant wanted changes to either scheduling field to update the other.
- **Choice** Use the most recently edited field and the remaining task minutes to calculate the other value. Estimate calendar dates by spreading the weekly budget evenly across the week.
- **Why** Learners can start from either a deadline or an available weekly budget and immediately see the corresponding plan.

### D23. Recalculate linked scheduling fields on Apply

- **When** Day 4
- **Area** Scheduling
- **Context** The participant wanted both inputs to stay editable without live recalculation until choosing **Apply schedule**.
- **Choice** Record which field was edited last in the browser. Calculate and save the corresponding values together when the form is submitted.
- **Why** Learners can enter either value without a second field changing while they type.

### D24. Require explicit activation of Apply schedule

- **When** Day 4
- **Area** Scheduling
- **Context** Pressing Enter in a scheduling field could submit the form through the browser's default button behavior.
- **Choice** Use the button's activation to request submission and verify that Enter on either input keeps the form open. Serve the profile page without caching.
- **Why** Editing a value and applying the schedule remain distinct actions.
