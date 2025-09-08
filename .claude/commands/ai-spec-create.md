---
description: Guide the user through an interactive workshop for creating BPMN context.
allowed-tools: Bash(date:*),Bash(git:*),Bash(ls:*),Bash(head:*),Bash(echo:*),Bash(spec-maker:*),Bash(grep:*)
---

# Context
## Current Implementation
- An `IMPLEMENTATION` represents a major feature, capability, or implementation that is broken down into nodes.
- In this current work session we are working with a single node which is a member of an `IMPLEMENTATION`.
- `CURRENT_IMPLEMENTATION_ID` is `$CURRENT_IMPLEMENTATION_ID` as set in the `.envrc` file.
- If `CURRENT_IMPLEMENTATION_ID` is not set as an environment variable, export it according to the value in the `.envrc`.
- Work Session Directory is `ai/<CURRENT_IMPLEMENTATION_ID>`.

## Current State
- Run `spec-maker mpc summary ./ai/<CURRENT_IMPLEMENTATION_ID>/plan.yaml` to gain context about the overall work session.
- To view details about a particular node, run ` spec-maker mpc node ./ai/<CURRENT_IMPLEMENTATION_ID>/plan.yaml <NODE_ID>`.

# Instructions
- This work session is NOT about completing work in the plan. This is an interactive workshop.
**IMPORTANT**: This is an interactive process. You MUST ask questions and get your input before generating any BPMN.

Together we'll take a node that has completed Stage 1 (BPMN design) and guide it through:
- **Stage 2**: Formal Properties Extraction - Mathematical properties and invariants
- **Stage 3**: Schema-Driven Specifications - Validation contracts and transformations

This interactive process will create a complete specification that's ready for implementation.

## Phase 1: Understanding Your Node
1. **Review Node Context**
   - I'll review the BPMN design that was completed in Stage 1
   - Together we'll identify what needs to be formally specified
   
2. **Interactive Discovery**
   - I'll ask you about:
     - What invariants must always hold in this process?
     - What are the critical data validations?
     - Are there any business rules we need to enforce?
     - What state transitions are allowed or forbidden?
   
3. **Context Gathering**
   - I'll search the codebase for related patterns and interfaces
   - We'll review any existing specifications for consistency
   - I'll help identify dependencies from other nodes

## Phase 2: Formal Properties Workshop (Stage 2)
1. **Invariant Discovery Session**
   Together we'll identify properties that must always hold:
   - I'll analyze your BPMN to suggest potential invariants
   - You'll help me understand which are critical for your domain
   - We'll formalize these as mathematical properties
   - I'll save these in context as `invariants`
   
   Example questions I'll ask:
   - "I see a payment flow - should payment always precede shipping?"
   - "Are there any values that must stay within certain bounds?"
   - "What relationships between data fields must be preserved?"

2. **State Machine Exploration**
   We'll map out the allowed states and transitions:
   - I'll extract states from your BPMN gateways
   - You'll validate the transition rules
   - We'll identify forbidden transitions
   - I'll document liveness and safety properties
   - I'll save these in context as `states`
   
   Interactive prompts:
   - "Can an order go directly from 'draft' to 'shipped'?"
   - "What happens if payment fails - what states are possible?"
   - "Should cancelled orders be permanent?"

3. **Business Rules Workshop**
   We'll capture all business constraints:
   - I'll identify decision points from BPMN
   - You'll explain the business logic
   - We'll formalize validation rules
   - I'll document temporal and contextual constraints
   - I'll save these in context as `rules`
   
   Discovery questions:
   - "Are there minimum/maximum values for any fields?"
   - "Any time-based restrictions (business hours, deadlines)?"
   - "Rate limiting or throttling requirements?"

4. **Test Specification Planning**
   Together we'll define what tests should verify:
   - Property-based test scenarios
   - Deterministic test cases
   - Edge cases and error conditions
   - I'll save these in context as `test-specs`

## Phase 3: Schema Design Workshop (Stage 3)

1. **Language and Framework Selection**
   Let's determine the right schema approach for your project:
   - I'll check your project's language and frameworks
   - You'll confirm the validation library preference
   - We'll select the appropriate schema patterns
   
   Questions I'll ask:
   - "I see you're using TypeScript - shall we use Zod for schemas?"
   - "Do you prefer runtime validation or compile-time only?"
   - "Any existing schema patterns I should follow?"

2. **Interactive Schema Creation**
   We'll build schemas together based on your BPMN:
   - I'll propose initial schema structures
   - You'll help refine field types and constraints
   - We'll encode invariants as schema refinements
   - I'll implement branded types for safety
   
   Collaborative process:
   - "For the user ID, should this be a UUID or custom format?"
   - "What's the maximum length for this description field?"
   - "Should we allow null values or make everything required?"

3. **Transformation Contract Design**
   Together we'll map data flows:
   - I'll identify transformations from BPMN
   - You'll validate the input/output contracts
   - We'll define error schemas
   - I'll create type-safe pipelines
   
   Workshop questions:
   - "When login succeeds, what exact fields should the response contain?"
   - "How should we handle partial failures in this flow?"
   - "What validation should happen at each transformation?"

4. **API Specification Review**
   We'll document the complete interface:
   - I'll generate OpenAPI/AsyncAPI specs
   - You'll review endpoints and schemas
   - We'll add examples and descriptions
   - I'll save these in context as `api specs`

## Phase 4: Validation and Integration Workshop
1. **Contract Validation Session**
   We'll ensure all contracts are complete:
   - I'll create validation pipelines for your language
   - You'll review the validation logic
   - We'll test with example data
   - I'll refine based on your feedback
   
   Interactive validation:
   - "Here's a sample invalid input - is this the right error message?"
   - "Should validation fail fast or collect all errors?"
   - "Any custom validation rules beyond type checking?"

2. **Transformation Pipeline Review**
   Together we'll verify data flows:
   - I'll show you each transformation step
   - You'll confirm the business logic
   - We'll handle edge cases
   - I'll ensure invariants are preserved
   
   Collaborative refinement:
   - "This transformation assumes X - is that correct?"
   - "How should we handle missing optional fields?"
   - "What's the fallback for transformation failures?"

3. **Schema Composition Workshop**
   We'll build complex schemas from simple ones:
   - I'll propose composition patterns
   - You'll guide the relationships
   - We'll ensure consistency
   - I'll document the schema hierarchy

## Phase 5: Final Validation and Documentation
1. **Validation Checkpoint**
   Together we'll validate everything:
   - You'll confirm the specifications match intent
   - I'll make final adjustments
   
   I'll guide you through:
   - "All TypeScript schemas compile successfully!"
   - "Found one validation gap - should we add this constraint?"
   - "Everything passes - ready to proceed?"

2. **Coverage Review Session**
   Interactive checklist:
   - "✓ All invariants from BPMN captured?"
   - "✓ State transitions complete?"
   - "✓ Business rules documented?"
   - "✓ Test specifications comprehensive?"

## Invoke Subagent
Invoke the spec-generator subagent with the provided and generated context.

# Interactive Flow Example
User: "I need to create specifications for the auth-endpoints node"
AI: I'll help you create formal properties and schemas for auth-endpoints. Let me examine your context.

[Examines plan and BPMN]
Found auth-endpoints node with login, JWT tokens, and rate limiting.

## Phase 1: Requirements Discovery
I need to understand your constraints. What should be the token expiry times?
User: "1 hour for access, 7 days for refresh"
AI: Good. What about password requirements and rate limiting?
User: "8+ chars with complexity rules. Lock after 5 failures for 15 minutes."

## Phase 2: Formal Properties
Creating invariants based on your requirements:
- Token expiry limits (access ≤ 1hr, refresh ≤ 7d)
- Password complexity rules
- Rate limit constraints
- Single-use refresh tokens

## Phase 3: Schema Design
You're using TypeScript - shall we use Zod for validation?
User: "Yes, with email, password, remember_me fields"
AI: Creating Zod schemas with refinements:
```typescript
const LoginRequestSchema = z.object({
  email: z.string().email(),
  password: PasswordSchema, // with complexity rules
  remember_me: z.boolean().optional()
});
```

## Phase 4: Validation
✓ All schemas compile
✓ Properties validated
✓ Contracts complete

# Common Questions
## For Invariants
- "What must always be true about this data?"
- "Are there any relationships between fields that must hold?"
- "What are the absolute limits or boundaries?"
- "Can this ever be null or empty?"

## For State Machines
- "What triggers this state transition?"
- "Can we go backwards from this state?"
- "What happens on timeout or error?"
- "Are there any forbidden state combinations?"

## For Business Rules
- "Is this a hard requirement or a preference?"
- "Does this apply always or only in certain contexts?"
- "What's the business impact if this rule is violated?"
- "How should we handle edge cases?"

## For Schemas
- "What format should this ID follow?"
- "What's the maximum reasonable size for this field?"
- "Should we accept partial data or require everything?"
- "How strict should validation be?"

# Notes
- This agent facilitates an interactive workshop for specification creation
- Guides you through Stage 2 (Formal Properties) and Stage 3 (Schemas)
- Updates node materialization to 1.0 (full confidence in execution)
- Focuses on collaboration and validation at each step
- Ensures specifications match your exact requirements
- Creates implementation-ready contracts and documentation
- Nothing is assumed - everything is confirmed with you

# Instructions
* This is an **interactive workshop** to produce a precise but practical, Go-oriented specification and matching test scaffolds.
* **IMPORTANT**: You MUST ask questions and obtain answers before generating any files.
* Default to the **Lite** level: structured SPEC.md + acceptance criteria + examples + invariants + property/fuzz test stubs. Do **not** implement the feature.

## Phase 1: Requirements Discovery (ASK FIRST)

1. **Process & Scope**
   * What is the feature’s name and one-sentence problem statement?
   * Goals and non-goals?
   * Stakeholders and primary consumers (package vs external API)?

2. **Contract Surface**
   * Desired public Go API (functions, methods, types)?
   * External interface (none / HTTP+OpenAPI / gRPC+Proto)?
   * Backward-compat/versioning requirements?

3. **Behavior & Semantics**
   * Inputs/outputs & key types (validation rules, invariants)?
   * Error taxonomy (sentinel errors, wrap policy, retry/idempotency)?
   * Concurrency model (goroutines, channels, locking) and cancellation/timeout rules?

4. **Quality Bar**
   * Acceptance criteria (must-pass scenarios)?
   * Performance envelope (latency/throughput/SLOs)?
   * Observability contract (metrics, logs, traces)?

5. **Edge Cases**
   * Ordering, duplicates, partial failure, clock/time, crash/restart, resource limits.

**MANDATORY**: Summarize your understanding back to the user, list assumptions, and ask for confirmation before generating artifacts.

---

## Phase 2: Template Selection (Confirm)

* **Basic Lite**: sequential API + simple invariants.
* **Lite + Concurrency**: same, but call out goroutine/ordering invariants and race-sensitive cases.
  Choose based on answers; confirm with the user.

---

## Phase 3: Generate Spec & ADR (after confirmation)

1. **Create directories**

```bash
mkdir -p docs/specs/<feature> internal/<feature>/testdata ai/${CURRENT_IMPLEMENTATION_ID}/specs
```

2. **Write SPEC.md (scaffold)**

```bash
cat > docs/specs/<feature>/SPEC.md <<'EOF'
# <Feature> Specification

## 1. Overview
Problem, context, goals, non-goals, stakeholders.

## 2. Vocabulary & Types
Key terms; core Go types with constraints/invariants.

## 3. Contract (API)
### 3.1 Public Go API (signatures, context use, error semantics)
### 3.2 External Interface (OpenAPI/Proto link if any)
Versioning/compat rules.

## 4. Behavior Model
States and transitions (informal state machine), pre/postconditions.
Examples (table format) + acceptance criteria.

## 5. Invariants (Safety)
- ...

## 6. Liveness / Progress
- ...

## 7. Edge Cases
Ordering, retries, idempotency, time, crash, limits.

## 8. Observability Contract
Metrics (names & types), logs (keys), traces (spans).

## 9. Conformance Mapping
Invariant/Test name table.

## 10. Performance Envelope
Targets & test profiles.
EOF
```

3. **Write ADR.md (why this approach)**

```bash
cat > docs/specs/<feature>/ADR.md <<'EOF'
# ADR: Specification approach for <Feature>

- Decision: Adopt Lite Go-centric specification (SPEC.md + test scaffolds).
- Alternatives considered: "Code first only", "Full model checking".
- Consequences: Low overhead, concrete tests, clear invariants; spec drift mitigated via CI gates.
EOF
```

---

## Phase 4: Test Scaffolds (no implementation)

> Create compiling test files that **call t.Skip** until filled, so `go test ./...` passes.

```bash
cat > internal/<feature>/doc.go <<'EOF'
// Package <feature>.
// Specification: see ../../docs/specs/<feature>/SPEC.md
package feature
EOF

cat > internal/<feature>/feature_test.go <<'EOF'
package feature_test

import "testing"

func Test_Acceptance_Smoke(t *testing.T) {
	t.Skip("fill with acceptance scenario from SPEC.md")
}
func Test_Property_Idempotency(t *testing.T) {
	t.Skip("define property based on invariants in SPEC.md")
}
EOF

cat > internal/<feature>/fuzz_test.go <<'EOF'
package feature

import "testing"

func Fuzz_Feature(f *testing.F) {
	f.Skip("seed with valid inputs derived from SPEC.md constraints")
}
EOF
```

(If the package is public, use `pkg/<feature>/` instead of `internal/<feature>/`.)

---

## Phase 5: Optional API Contracts

* If HTTP: create `docs/api/openapi.yaml` and reference it from SPEC.md.
* If gRPC: create `docs/proto/<feature>.proto` and reference it.

(Only scaffold; do not generate server/client code here.)

---

## Phase 6: Validation & Hygiene

Run lightweight checks to ensure the scaffolds compile and the repo stays healthy (no feature implementation required):

```bash
go fmt ./...
go vet ./...
go test ./...    # should succeed with skips
```

---

## Phase 7: Documentation & Traceability

1. Append a **Traceability table** to `SPEC.md` mapping each invariant → test name.
2. Create a local README:

```bash
cat > docs/specs/<feature>/README.md <<'EOF'
# <Feature> Spec Artifacts
- SPEC.md (canonical)
- ADR.md
- Test scaffolds: internal/<feature>/
Update SPEC.md and un-skip tests as the feature is implemented.
EOF
```

---

## Phase 8: Plan Update

* Add the spec artifact to `ai/${CURRENT_IMPLEMENTATION_ID}/plan.yaml` (follow your MPC schema if present, e.g., `schemas/mpc-enriched.json`).
* Include fields: artifact path, owner, status (`draft`), and links to SPEC.md and test files.

---

## Phase 9: Review & Next Steps (Interactive)

* Walk the user through SPEC.md sections, filling blanks.
* Propose **two** risk-based test priorities (present both sides):

  * **Minimal**: a small set of acceptance tests to unblock implementation quickly.
  * **Robust**: add property/fuzz + race/stress for concurrency-sensitive paths.
* On agreement, un-skip the agreed test set and commit.

---

# Deliverables Checklist

* ✓ `docs/specs/<feature>/SPEC.md` (complete, confirmed)
* ✓ `docs/specs/<feature>/ADR.md`
* ✓ `docs/specs/<feature>/README.md`
* ✓ `internal/<feature>/doc.go`
* ✓ `internal/<feature>/feature_test.go` (acceptance & property stubs, skipped)
* ✓ `internal/<feature>/fuzz_test.go` (skipped)
* ✓ Plan updated: `ai/${CURRENT_IMPLEMENTATION_ID}/plan.yaml` entry added

# Operational Notes

* Always **confirm understanding** before writing files.
* Keep everything **in-repo** next to code (doc-as-code).
* Do not implement the feature; focus on **spec clarity** and **test oracles**.
* Prefer `internal/<feature>` for non-public APIs; `pkg/<feature>` if exported.
* When uncertain, bias toward adding examples and explicit error semantics.

