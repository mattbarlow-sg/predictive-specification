package mpc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateRequiredFields(t *testing.T) {
	tests := []struct {
		name        string
		yamlContent string
		expectValid bool
		expectError string
	}{
		{
			name: "Valid with empty strings for optional Phase 0 and Phase 1",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: ""
global_bpmn: ""
context:
  business_goal: "Test goal"
  non_functional_requirements:
    - "Requirement 1"
architecture:
  overview: "Test overview"
  adrs: []
  constraints:
    - "Constraint 1"
tooling:
  primary_language: "Go"
  secondary_languages: []
  frameworks: []
  coding_standards:
    lint: "golint"
    formatting: "gofmt"
    testing: "go test"
entry_node: "node1"
nodes:
  - id: "node1"
    status: "Ready"
    materialization: 1.0
    description: "Test node"
    detailed_description: "Test node description"
    subtasks:
      - description: "Task 1"
        completed: false
    acceptance_criteria:
      - "Criteria 1"
    definition_of_done: "Done when complete"
    downstream: []`,
			expectValid: true,
		},
		{
			name: "Valid with paths for Phase 0 and Phase 1",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: "docs/design.json"
global_bpmn: "docs/process.bpmn"
context:
  business_goal: "Test goal"
  non_functional_requirements:
    - "Requirement 1"
architecture:
  overview: "Test overview"
  adrs:
    - "docs/adr/ADR-001.md"
    - "docs/adr/ADR-002.md"
  constraints:
    - "Constraint 1"
tooling:
  primary_language: "Go"
  secondary_languages: []
  frameworks: []
  coding_standards:
    lint: "golint"
    formatting: "gofmt"
    testing: "go test"
entry_node: "node1"
nodes:
  - id: "node1"
    status: "Ready"
    materialization: 1.0
    description: "Test node"
    detailed_description: "Test node description"
    subtasks:
      - description: "Task 1"
        completed: false
    acceptance_criteria:
      - "Criteria 1"
    definition_of_done: "Done when complete"
    downstream: []`,
			expectValid: true,
		},
		{
			name: "Invalid - missing design_output field",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
# design_output is missing
global_bpmn: ""
context:
  business_goal: "Test goal"
  non_functional_requirements:
    - "Requirement 1"
architecture:
  overview: "Test overview"
  adrs: []
  constraints:
    - "Constraint 1"
tooling:
  primary_language: "Go"
  secondary_languages: []
  frameworks: []
  coding_standards:
    lint: "golint"
    formatting: "gofmt"
    testing: "go test"
entry_node: "node1"
nodes:
  - id: "node1"
    status: "Ready"
    materialization: 1.0
    description: "Test node"
    detailed_description: "Test node description"
    subtasks:
      - description: "Task 1"
        completed: false
    acceptance_criteria:
      - "Criteria 1"
    definition_of_done: "Done when complete"
    downstream: []`,
			expectValid: false,
			expectError: "design_output",
		},
		{
			name: "Invalid - missing global_bpmn field",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: ""
# global_bpmn is missing
context:
  business_goal: "Test goal"
  non_functional_requirements:
    - "Requirement 1"
architecture:
  overview: "Test overview"
  adrs: []
  constraints:
    - "Constraint 1"
tooling:
  primary_language: "Go"
  secondary_languages: []
  frameworks: []
  coding_standards:
    lint: "golint"
    formatting: "gofmt"
    testing: "go test"
entry_node: "node1"
nodes:
  - id: "node1"
    status: "Ready"
    materialization: 1.0
    description: "Test node"
    detailed_description: "Test node description"
    subtasks:
      - description: "Task 1"
        completed: false
    acceptance_criteria:
      - "Criteria 1"
    definition_of_done: "Done when complete"
    downstream: []`,
			expectValid: false,
			expectError: "global_bpmn",
		},
		{
			name: "Invalid - missing adrs field",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: ""
global_bpmn: ""
context:
  business_goal: "Test goal"
  non_functional_requirements:
    - "Requirement 1"
architecture:
  overview: "Test overview"
  # adrs is missing
  constraints:
    - "Constraint 1"
tooling:
  primary_language: "Go"
  secondary_languages: []
  frameworks: []
  coding_standards:
    lint: "golint"
    formatting: "gofmt"
    testing: "go test"
entry_node: "node1"
nodes:
  - id: "node1"
    status: "Ready"
    materialization: 1.0
    description: "Test node"
    detailed_description: "Test node description"
    subtasks:
      - description: "Task 1"
        completed: false
    acceptance_criteria:
      - "Criteria 1"
    definition_of_done: "Done when complete"
    downstream: []`,
			expectValid: false,
			expectError: "adrs",
		},
	}

	// Get the absolute schema path
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	schemaPath := filepath.Join(wd, "../../schemas/mpc.json")
	if _, err := os.Stat(schemaPath); os.IsNotExist(err) {
		t.Skipf("Schema file not found at %s, skipping validation tests", schemaPath)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a temporary file with the test content
			tmpfile, err := os.CreateTemp("", "test-*.yaml")
			if err != nil {
				t.Fatal(err)
			}
			defer os.Remove(tmpfile.Name())

			if _, err := tmpfile.Write([]byte(tt.yamlContent)); err != nil {
				t.Fatal(err)
			}
			if err := tmpfile.Close(); err != nil {
				t.Fatal(err)
			}

			// Validate the file
			validator := NewValidator(schemaPath, false)
			result, err := validator.ValidateFile(tmpfile.Name())

			if tt.expectValid {
				if err != nil {
					t.Errorf("Expected validation to succeed, but got error: %v", err)
				}
				if result != nil && !result.Valid {
					t.Errorf("Expected validation to be valid, but got invalid with errors: %v", result.Errors)
				}
			} else {
				if err == nil && (result == nil || result.Valid) {
					t.Errorf("Expected validation to fail, but it succeeded")
				}
				if tt.expectError != "" && err != nil && !contains(err.Error(), tt.expectError) {
					found := false
					if result != nil {
						for _, e := range result.Errors {
							if contains(e.Path, tt.expectError) || contains(e.Message, tt.expectError) {
								found = true
								break
							}
						}
					}
					if !found {
						t.Errorf("Expected error to contain '%s', but got: %v", tt.expectError, err)
					}
				}
			}
		})
	}
}

func TestValidateFileExtensions(t *testing.T) {
	tests := []struct {
		name         string
		designOutput string
		globalBPMN   string
		adrs         []string
		expectWarn   []string
	}{
		{
			name:         "Valid extensions",
			designOutput: "docs/design.json",
			globalBPMN:   "docs/process.bpmn",
			adrs:         []string{"docs/adr/ADR-001.md", "docs/adr/ADR-002.md"},
			expectWarn:   []string{},
		},
		{
			name:         "Invalid design_output extension",
			designOutput: "docs/design.txt",
			globalBPMN:   "",
			adrs:         []string{},
			expectWarn:   []string{"design_output", ".json"},
		},
		{
			name:         "Invalid global_bpmn extension",
			designOutput: "",
			globalBPMN:   "docs/process.xml",
			adrs:         []string{},
			expectWarn:   []string{"global_bpmn", ".json or .bpmn"},
		},
		{
			name:         "Invalid ADR extension",
			designOutput: "",
			globalBPMN:   "",
			adrs:         []string{"docs/adr/ADR-001.txt"},
			expectWarn:   []string{"adrs", ".md"},
		},
		{
			name:         "Empty strings are valid",
			designOutput: "",
			globalBPMN:   "",
			adrs:         []string{},
			expectWarn:   []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mpc := &MPC{
				DesignOutput: tt.designOutput,
				GlobalBPMN:   tt.globalBPMN,
				Architecture: Architecture{
					ADRs: tt.adrs,
				},
			}

			validator := NewValidator("", false)
			_, warnings := validator.validateSemantics(mpc)

			if len(tt.expectWarn) == 0 {
				if len(warnings) > 0 {
					t.Errorf("Expected no warnings, but got: %v", warnings)
				}
			} else {
				found := false
				for _, warn := range warnings {
					for _, expected := range tt.expectWarn {
						if contains(warn.Path, expected) || contains(warn.Message, expected) {
							found = true
							break
						}
					}
				}
				if !found {
					t.Errorf("Expected warnings containing %v, but got: %v", tt.expectWarn, warnings)
				}
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && len(substr) > 0 && 
		(s[0:len(substr)] == substr || (len(s) > len(substr) && contains(s[1:], substr))))
}