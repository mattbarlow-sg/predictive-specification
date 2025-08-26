---
description: Create an Architecture Decision Record with AI assistance
allowed-tools: Bash(date:*),Bash(git:*),Bash(ls:*),Bash(head:*),Bash(echo:*),Bash(./workflows:*),Bash(grep:*)
---
# Context
- `CURRENT_IMPLEMENTATION_ID` is !`echo $CURRENT_IMPLEMENTATION_ID` as set in the `.envrc` file.
- Review context in !`ls -al ai/${CURRENT_IMPLEMENTATION_ID}` `ai/<CURRENT_IMPLEMENTATION_ID>`.
- Recent ADRs: !`ls -t docs/adr/*.json 2>/dev/null | head -5 || echo "No existing ADRs"`

# Instructions

I will help you create Architecture Decision Records (ADRs) through an interactive
process. The ADRs will be generated in the `ai/<CURRENT_IMPLEMENTATION_ID>/adrs` directory.

## Phase 1: Context Gathering

1. **Understand the Decision Contexts**
   - Examine the provided context and determine the architectural decision points
   - If not clear about any of them, ask for clarification about:
     - What problems are we trying to solve? (minimum 10 characters required)
     - What's the current situation/background?
     - Are there any constraints or assumptions we should document?
     - Search codebase for related context using Grep/Glob if needed
    - Output: A list of architectural decisions to make

2. **Loop Through ADRs**
  - For EACH decision, complete the following phases with the user one at a time.

## Phase 2: Options Discovery (For Each Decision)
1. **Research Options**
   - Based on the problem, research potential solutions:
     - Use WebSearch for industry best practices
     - Look for similar decisions in the codebase
     - Identify at least 2-3 viable options
   
2. **Document Each Option**
   - For each option, gather:
     - Clear name and description
     - Pros (advantages)
     - Cons (disadvantages)
   
## Phase 3: Decision Making (For Each Decision)
1. **Choose Option**
   - Present the options with their pros/cons
   - Ask which option the user wants to choose
   - Ask for the rationale behind this choice
   
2. **Identify Consequences**
   - Based on the chosen option, help identify:
     - Positive consequences (at least one required)
     - Negative consequences (important to document)
     - Neutral consequences (optional)

## Phase 4: Generate ADRs
1. **Collect Metadata** (optional)
   - Status (default is "draft", can be: proposed, accepted, etc.)
   - Tags for categorization
   - Keywords for searchability
   
2. **Write ADRs**
   - Review the ADR schema in @schemas/adr.json.
   - Construct the complete adr with all collected information.
   
3. **Execute Generation**
   - Create the `ai/<CURRENT_IMPLEMENTATION_ID>/adrs` if it does not exist.
   - Write the adrs to this directory.
   - Validate the generated files: `spec-maker validate adr <filename>`
   - Generate markdown version: `spec-maker adr render ai/<CURRENT_IMPLEMENTATION_ID>/adrs/<filename>.json -output ai/<CURRENT_IMPLEMENTATION_ID>/adrs/<filename>.json`

## Phase 5: Review and Finalize

1. **Show Results**
   - Display the generated ADR (use Read to show the markdown version)
   - Ask if any modifications are needed
   
2. **Final Checklist**
   - ✓ Problem statement is clear (min 10 chars)
   - ✓ Background provides context
   - ✓ At least one option was documented
   - ✓ Decision and rationale are clear
   - ✓ Consequences are identified
   - ✓ File passes validation

# Interactive Flow Example

```
User: "I need to decide on a caching strategy"

AI: I'll help you create an ADR for your caching strategy decision. Let me gather some information.

First, can you describe the specific problem you're trying to solve with caching? What performance or scalability issues are you facing?

User: "Our API response times are slow (3-5 seconds) for frequently accessed data. We're hitting the database too often for data that rarely changes."

AI: That's a clear problem. Now, what's the current situation? Are you using any caching currently, and what's your system architecture like?

<CONTINUE>

spec-maker adr validate ai/<CURRENT_IMPLEMENTATION_ID>/adrs/ADR-0001-redis-caching.json

[Generates Markdown]:
spec-maker adr generate ai/<CURRENT_IMPLEMENTATION_ID>/adrs/ADR-0001-redis-caching.json ai/<CURRENT_IMPLEMENTATION_ID>/adrs/ADR-0001-redis-caching.md

AI: ADR created successfully! 

- ID: ADR-0001
- Title: "Use Redis for API response caching"
- Status: proposed
- Files created:
  - docs/adr/ADR-0001-redis-caching.json
  - docs/adr/ADR-0001-redis-caching.md

Would you like me to show you the generated ADR or make any modifications?
```

# Notes

- The command uses the CLI tool for validation and generation
- Interactive process guides users through all required fields
- Validates input as it's collected
- Generates both JSON and Markdown outputs
- Can research options using WebSearch
- Flexible enough to skip optional sections
- Provides a complete audit trail of the decision
