---
description: Begin ai assisted workflow for a work session
allowed-tools: Bash(date:*),Bash(ls:*)
---

# Context
- `work-session-id` is !`date +%s`-`<three-word-description-of-provided-context>`

# Instructions
## Setup
- Run `export CURRENT_IMPLEMENTATION_ID=<work-session-id>`.
- Update the `CURRENT_IMPLEMENTATION_ID` value in `.envrc`. Replace it if it is already set.
- Export `CURRENT_IMPLEMENTATION_ID` as an environment variabl3.
- Create a directory called `ai/<CURRENT_IMPLEMENTATION_ID>`.
- In this directory, create four files: `plan.yaml`, `log.md`, `architecture.md`, and `summary.md`.
## Design Of The Plan
- Examine the context provided by the user.
- It the provided context enough to create the plan?
- If so, generate the plan but don't save anything. Store it in your local context.
- **Important** Look at the codebase. Use the tree-stter MCP to assist. Does this plan require an overall BPNM specification?
## Mising Context
- If context is missing to satisfy the requirements for @schemas/mpc.json, you are a
  workshop coordinator. As the user for data necessary to formulate the plan. Ask
  questions a few at a time until you have enough context to satisfy the scheme.
- Invoke the plan-generator subagent to complete implementaton of the plan.
- STOP after the subagent has completed.
## Discovery
- Analyze the request and list the related components.
- Document component properties and relationships: Imports, method calls, interfaces.
- Scan for semantically similar components: Files with similar patterns.
- Search for related documentation online.
- If after the investigation you need additional context, stop and ask the user.
- Document the results of your discovery, including upstream documentation links, to `ai/<CURRENT_IMPLEMENTATION_ID>/architecture.md`.
## Plan
- Create the plan according to the MPC specification `schemas/mpc.json`
- Set materialization scores based on execution confidence:
  - First node (immediate next step): 0.8-1.0 (high confidence we'll execute this)
  - Second node: 0.5-0.7 (moderate confidence, some dependencies on first node)
  - Third node and beyond: 0.2-0.4 (lower confidence, many unknowns)
  - Distant nodes: 0.1-0.2 (highly speculative, likely to change)
  - Remember: materialization is about confidence in executing the step as planned, NOT about implementation completeness
- Write the plan to the `ai/<CURRENT_IMPLEMENTATION_ID>/plan.yaml`.
- Validate the plan with `spec-maker mpc validate ai/<CURRENT_IMPLEMENTATION_ID>/plan.yaml`
- Ensure the structure of the plan looks correct with `spec-maker mpc discover ai/<CURRENT_IMPLEMENTATION_ID>/plan.yaml`
- Stop when the plan is generated. Do not start implementation.
