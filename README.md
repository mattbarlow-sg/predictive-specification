# Specification Agent - Development Utilities

A collection of development helper utilities for spec-driven development using Model Predictive Control (MPC) philosophy.

## Overview

This project contains extracted development tools and workflows that can be used as a template or package in other projects to follow a structured development process based on MPC principles.

## Spec-Driven Development Workflow

Our development process follows a structured, multi-stage approach:

1. **Design Thinking** - Define problem space and success criteria
2. **BPMN (Optional)** - Model complex workflows and processes  
3. **Architecture Decision Records** - Document key architectural choices
4. **MPC Planning** - Create adaptive plans with materialization scores
5. **Node Execution** - Implement nodes through formal stages:
   - Stage 1: BPMN Process Design (if needed)
   - Stage 2: Formal Modeling (properties & invariants)
   - Stage 3: Schema Specifications (validation contracts)
   - Stage 4: Implementation
   - Stage 5: Human Review

**[Read the complete workflow documentation](docs/spec-driven-development.md)** for detailed stage descriptions and best practices.

## Components

### 1. Claude Commands & Agents (`.claude/`)

Custom Claude commands and agents for development workflows:

**Commands:**
- `ai-adr-create` - Create Architecture Decision Records
- `ai-bpmn-create` - Create BPMN workflows
- `ai-nodes-implement` - Implement MPC nodes
- `ai-plan-advance` - Advance MPC plans
- `ai-plan-create` - Create new MPC plans
- `ai-spec-create` - Create specifications

**Agents:**
- `adr-advisor` - ADR guidance and review
- `bpmn-generator` - BPMN workflow generation
- `node-implementer` - MPC node implementation
- `plan-generator` - MPC plan generation
- `spec-generator` - Specification generation

### 2. MPC Schema (`schemas/`)

JSON schema for validating MPC documents:
- `mpc.json` - Comprehensive MPC schema with detailed artifact categorization

### 3. Documentation (`docs/`)

- **`spec-driven-development.md`** - Complete spec-driven development workflow
- `mpc-concepts.md` - Core MPC concepts and philosophy  
- `bpmn-concepts.md` - BPMN process modeling concepts
- `adr/` - Architecture Decision Records documentation
  - `README.md` - ADR system overview and usage
  - `SCHEMA.md` - ADR schema reference
- `examples/` - Spec generator examples for different languages:
  - Go, Python, Rust, TypeScript

### 4. MPC Validation Tools (`cmd/mpc/`, `internal/mpc/`)

Go-based tools for validating and working with MPC files:
- Validation
- Rendering (text, JSON, YAML)
- Node discovery
- Summary generation

## MPC Philosophy

Model Predictive Control (MPC) brings robotics-style planning to software development. Each node in a plan carries a 0-to-1 materialization score expressing confidence in execution:

- **1.0**: Complete confidence - we can execute this step exactly as planned
- **0.5**: Moderate confidence - known uncertainties exist
- **0.1**: Low confidence - highly speculative, will likely change

This approach keeps development agile by allowing pivots based on lessons learned during execution.

**[Read the full MPC documentation](docs/mpc-concepts.md)** for detailed information about materialization scores, artifact organization, and the benefits of this approach.

### Artifact Organization

MPC uses a comprehensive artifact structure organized by development stage:
- **Properties**: Invariants, states, rules, test specifications
- **Specifications**: API specs, formal models, schemas
- **Schemas**: Validation, transformations, contracts
- **Tests**: Property-based, fuzz, contract, unit, integration, e2e

All artifacts are namespaced under `ai/<plan_name>/` for clear organization.

## Usage

### In Other Projects

1. Copy this entire directory structure to your project, or
2. Reference it as a template for setting up development workflows

### Using the MPC Tool

The `mpc` script provides comprehensive MPC workflow management:

```bash
# Validate an MPC file structure
./mpc validate examples/sample-mpc.yaml

# Render an MPC plan in different formats
./mpc render examples/sample-mpc.yaml text
./mpc render examples/sample-mpc.yaml json
./mpc render examples/sample-mpc.yaml yaml

# Get a summary of an MPC plan
./mpc summary examples/sample-mpc.yaml

# Discover nodes ready to work on
./mpc discover examples/sample-mpc.yaml

# Get details about a specific node
./mpc node examples/sample-mpc.yaml setup-project-structure
```

Note: Advanced features require Python 3 with PyYAML. Basic validation works without Python.

### Using Claude Commands

The `.claude/` directory contains commands and agents that can be invoked within Claude to assist with development tasks. These are automatically recognized when the directory is present in your project.

## Integration

To use these utilities in another project (like `../workflows`):

1. Copy the entire `specification-agent` directory to your project root
2. Or reference individual components as needed
3. Customize the commands and agents for your specific domain

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
