package main

import (
	"bytes"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscoverMPCGlobalChecks(t *testing.T) {
	tests := []struct {
		name           string
		yamlContent    string
		expectedOutput string
	}{
		{
			name: "Missing global_bpmn field",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: ""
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
			expectedOutput: "Define or Decline global BPMN",
		},
		{
			name: "Empty global_bpmn field",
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
			expectedOutput: "Define or Decline global BPMN",
		},
		{
			name: "Global BPMN exists but ADRs missing",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: ""
global_bpmn: "docs/process.bpmn"
context:
  business_goal: "Test goal"
  non_functional_requirements:
    - "Requirement 1"
architecture:
  overview: "Test overview"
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
			expectedOutput: "Define or Decline global ADRs",
		},
		{
			name: "Global BPMN exists but ADRs empty array",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: ""
global_bpmn: "docs/process.bpmn"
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
			expectedOutput: "Define or Decline global ADRs",
		},
		{
			name: "Both global BPMN and ADRs present - should proceed to node discovery",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: ""
global_bpmn: "docs/process.bpmn"
context:
  business_goal: "Test goal"
  non_functional_requirements:
    - "Requirement 1"
architecture:
  overview: "Test overview"
  adrs:
    - "docs/adr/ADR-001.md"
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
    artifacts:
      bpmn: ""
    downstream: []`,
			expectedOutput: "Phase 4 Node Discovery",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary file with test content
			tmpDir, err := ioutil.TempDir("", "mpc-test")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(tmpDir)

			tmpFile := filepath.Join(tmpDir, "test.yaml")
			if err := ioutil.WriteFile(tmpFile, []byte(tt.yamlContent), 0644); err != nil {
				t.Fatal(err)
			}

			// Capture stdout
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			// Run discover command
			err = discoverMPC(tmpFile)

			// Restore stdout
			w.Close()
			os.Stdout = old

			// Read captured output
			var buf bytes.Buffer
			io.Copy(&buf, r)
			output := buf.String()

			// Check if expected output is present
			if !strings.Contains(output, tt.expectedOutput) {
				t.Errorf("Expected output to contain '%s', got: %s", tt.expectedOutput, output)
			}

			// Should not error
			if err != nil {
				t.Errorf("discoverMPC() returned unexpected error: %v", err)
			}
		})
	}
}

func TestIsEmptyArray(t *testing.T) {
	tests := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{
			name:     "Empty array",
			value:    []interface{}{},
			expected: true,
		},
		{
			name:     "Non-empty array",
			value:    []interface{}{"item"},
			expected: false,
		},
		{
			name:     "Not an array - string",
			value:    "not an array",
			expected: false,
		},
		{
			name:     "Not an array - nil",
			value:    nil,
			expected: false,
		},
		{
			name:     "Not an array - map",
			value:    map[string]interface{}{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isEmptyArray(tt.value)
			if result != tt.expected {
				t.Errorf("isEmptyArray() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestValidateSchemaWithOptionalFields(t *testing.T) {
	tests := []struct {
		name        string
		yamlContent string
		expectValid bool
	}{
		{
			name: "Valid without global_bpmn",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: ""
context:
  business_goal: "Test goal"
  non_functional_requirements:
    - "Requirement 1"
architecture:
  overview: "Test overview"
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
			name: "Valid without ADRs field",
			yamlContent: `version: "0.4"
plan_id: "123-test"
plan_name: "test"
design_output: ""
global_bpmn: "docs/process.bpmn"
context:
  business_goal: "Test goal"
  non_functional_requirements:
    - "Requirement 1"
architecture:
  overview: "Test overview"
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary file with test content
			tmpDir, err := ioutil.TempDir("", "mpc-schema-test")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(tmpDir)

			tmpFile := filepath.Join(tmpDir, "test.yaml")
			if err := ioutil.WriteFile(tmpFile, []byte(tt.yamlContent), 0644); err != nil {
				t.Fatal(err)
			}

			// Run validation
			err = validateMPC(tmpFile)

			if tt.expectValid && err != nil {
				t.Errorf("Expected validation to pass, but got error: %v", err)
			}
			if !tt.expectValid && err == nil {
				t.Errorf("Expected validation to fail, but it passed")
			}
		})
	}
}