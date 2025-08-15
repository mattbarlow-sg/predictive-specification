# MPC (Model Predictive Control) Philosophy

In robotics, Model Predictive Control (MPC) plans a full trajectory, executes a single control input, then replans from the new state—a rolling-horizon strategy that keeps the robot agile in uncertain environments. This approach brings the same principle to software planning: every node carries a 0-to-1 materialization score expressing our confidence in executing that step.

## Materialization Score: Confidence in Execution

The materialization score (0.0 to 1.0) represents **how confident we are that this step will be executed as currently planned**:
- **1.0**: Complete confidence - we know we can execute this step exactly as planned
- **0.5**: Moderate confidence - uncertainties exist that may affect execution  
- **0.0**: Highly speculative - this step will likely change based on earlier learnings

Think of crossing a river in fog:
- The stone right in front of you: materialization 1.0 (you can see it clearly)
- A stone you think you see 3 steps ahead: materialization 0.5 (might be there, might not)
- Your planned path 10 stones out: materialization 0.1 (purely speculative)

**Important**: Materialization is NOT about:
- How much code is written
- How complete the implementation is
- How many artifacts exist

It's purely about planning confidence and uncertainty. A node with complete specifications might still have low materialization if we're uncertain whether we'll execute it as planned (perhaps earlier steps will reveal better approaches).

The immediate next node typically has the highest score (ready to execute), while downstream nodes have lower scores, reflecting our uncertainty about distant future steps.

This quantifies the insight from "Why Greatness Cannot Be Planned": rigid end-to-end blueprints invite failure, whereas flexible, step-wise commitments let emergent opportunities guide the path to success. The system stays agile by keeping distant future nodes at low materialization, allowing pivots based on lessons learned during execution.

## MPC Artifact Structure

The MPC workflow system uses a comprehensive artifact format that provides detailed categorization of specs and tests, following the Spec Driven Design workflow stages:

```yaml
artifacts:
  # Stage 1: BPMN Process Design
  bpmn: "ai/payment-processing-system/bpmn/payment-flow.json"
  
  # Stage 2: Formal Properties and Invariants
  properties:
    invariants: "ai/payment-processing-system/properties/payment-invariants.json"
    states: "ai/payment-processing-system/properties/payment-state-machine.json"
    rules: "ai/payment-processing-system/properties/business-rules.json"
    test_specs: "ai/payment-processing-system/properties/test-specifications.json"
    generators: "ai/payment-processing-system/properties/payment-generators.ts"
  
  # Stage 2-3: Specifications
  specs:
    api: "ai/payment-processing-system/specs/payment-api.yaml"      # OpenAPI/Swagger
    models: "ai/payment-processing-system/specs/payment-state.tla"  # TLA+/Alloy
    schemas: "ai/payment-processing-system/specs/payment-schemas.json"  # JSON Schema
  
  # Stage 3: Schema Specifications
  schemas:
    validation: "ai/payment-processing-system/schemas/payment-validation.ts"
    transformations: "ai/payment-processing-system/schemas/payment-transforms.ts"
    contracts: "ai/payment-processing-system/schemas/payment-contracts.ts"
  
  # Stage 5: Generated Tests (after implementation)
  tests:
    property: "ai/payment-processing-system/tests/property/payment-flow/*"
    deterministic: "ai/payment-processing-system/tests/simulation/payment-flow/*"
    fuzz: "ai/payment-processing-system/tests/fuzz/payment-validation/*"
    contract: "ai/payment-processing-system/tests/contract/payment-api/*"
    unit: "ai/payment-processing-system/tests/unit/payment-service/*"
    integration: "ai/payment-processing-system/tests/integration/payment-service/*"
    e2e: "ai/payment-processing-system/tests/e2e/payment-scenarios/*"
```

This format is validated by `schemas/mpc.json`.

## Namespacing Convention

All artifacts should be namespaced under `ai/<plan_name>/` to:
- Avoid conflicts between different plans
- Clearly organize artifacts by project
- Follow a consistent structure

## Artifact Categories

### Properties
- **invariants**: System properties that must always hold true
- **states**: State machine definitions and properties
- **rules**: Business rules and constraints
- **test_specs**: Formal test specifications
- **generators**: Test data and scenario generators

### Specifications
- **api**: OpenAPI/Swagger specifications
- **models**: Formal models (TLA+, Alloy, etc.)
- **schemas**: JSON Schema definitions

### Schemas
- **validation**: Input/output validation schemas
- **transformations**: Data transformation specifications
- **contracts**: Interface contracts and types

### Tests
- **property**: Property-based tests
- **deterministic**: Simulation and replay tests
- **fuzz**: Fuzz testing scenarios
- **contract**: API contract tests
- **unit**: Unit tests
- **integration**: Integration tests
- **e2e**: End-to-end tests

## Benefits of the MPC Approach

1. **Adaptive Planning**: Plans evolve based on learnings from execution
2. **Risk Management**: Low materialization scores highlight uncertain areas
3. **Clear Prioritization**: High materialization nodes are ready for immediate work
4. **Artifact Organization**: Structured approach to managing specifications and tests
5. **Traceability**: Clear links between specifications, properties, and tests