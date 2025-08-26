package mpc

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xeipuuv/gojsonschema"
	"gopkg.in/yaml.v3"
)

var rootCmd = &cobra.Command{
	Use:   "mpc",
	Short: "MPC (Model Predictive Control) workflow management",
	Long: `MPC tools for validating and managing Model Predictive Control specifications.
	
The MPC philosophy brings robotics-style planning to software development,
where each node carries a materialization score expressing confidence in execution.`,
}

var validateCmd = &cobra.Command{
	Use:   "validate <file>",
	Short: "Validate an MPC file against the schema",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return validateMPC(args[0])
	},
}

var renderCmd = &cobra.Command{
    Use:   "render <file> [format]",
    Short: "Render MPC (markdown, yaml, json, text)",
    Args:  cobra.RangeArgs(1, 2),
    RunE: func(cmd *cobra.Command, args []string) error {
        format := "markdown"
        if len(args) > 1 {
            format = args[1]
        }
        return renderMPC(args[0], format)
    },
}

var summaryCmd = &cobra.Command{
	Use:   "summary <file>",
	Short: "Display a summary of an MPC plan",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return summaryMPC(args[0])
	},
}

var discoverCmd = &cobra.Command{
	Use:   "discover <file>",
	Short: "Discover what tasks can be worked on next",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return discoverMPC(args[0])
	},
}

var nodeCmd = &cobra.Command{
	Use:   "node <file> <node-id>",
	Short: "Display details about a specific node",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return nodeMPC(args[0], args[1])
	},
}

var generateCmd = &cobra.Command{
	Use:   "generate <plan-name> [language]",
	Short: "Generate a minimal MPC plan YAML file",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		language := "Python"
		if len(args) > 1 {
			language = args[1]
		}
		return generateMPC(args[0], language)
	},
}

// Execute runs the MPC command with the given arguments
func Execute(args []string) error {
	// Add commands
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(renderCmd)
	rootCmd.AddCommand(summaryCmd)
	rootCmd.AddCommand(discoverCmd)
	rootCmd.AddCommand(nodeCmd)
	rootCmd.AddCommand(generateCmd)

	// Set args
	rootCmd.SetArgs(args)

	// Execute
	return rootCmd.Execute()
}

func loadMPCFile(filename string) (map[string]interface{}, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %v", err)
	}

	var result map[string]interface{}
	if err := yaml.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %v", err)
	}

	return result, nil
}

func validateMPC(filename string) error {
	data, err := loadMPCFile(filename)
	if err != nil {
		return err
	}

	// Check for required fields
	required := []string{"version", "plan_id", "plan_name", "design_output", "context", "architecture", "tooling", "entry_node", "nodes"}
	var missing []string
	for _, field := range required {
		if _, ok := data[field]; !ok {
			missing = append(missing, field)
		}
	}

	if len(missing) > 0 {
		fmt.Printf("✗ Invalid MPC file: missing required fields: %v\n", missing)
		return fmt.Errorf("validation failed")
	}

	// Try to validate against schema if it exists
	schemaPath := filepath.Join(filepath.Dir(os.Args[0]), "..", "..", "schemas", "mpc.json")
	if _, err := os.Stat(schemaPath); err == nil {
		schemaLoader := gojsonschema.NewReferenceLoader("file://" + schemaPath)
		
		// Convert data to JSON for schema validation
		jsonData, _ := json.Marshal(data)
		documentLoader := gojsonschema.NewBytesLoader(jsonData)
		
		result, err := gojsonschema.Validate(schemaLoader, documentLoader)
		if err != nil {
			fmt.Printf("⚠ Schema validation error: %v\n", err)
		} else if !result.Valid() {
			fmt.Println("✗ Schema validation failed:")
			for _, err := range result.Errors() {
				fmt.Printf("  - %s\n", err)
			}
			return fmt.Errorf("schema validation failed")
		}
	}

	fmt.Println("✓ MPC file structure is valid")
	fmt.Printf("  Plan ID: %v\n", data["plan_id"])
	fmt.Printf("  Plan Name: %v\n", data["plan_name"])
	fmt.Printf("  Version: %v\n", data["version"])
	
	if nodes, ok := data["nodes"].([]interface{}); ok {
		fmt.Printf("  Nodes: %d\n", len(nodes))
	}

	return nil
}

func renderMPC(filename string, format string) error {
    data, err := loadMPCFile(filename)
    if err != nil {
        return err
    }

    switch format {
    case "json":
        encoder := json.NewEncoder(os.Stdout)
        encoder.SetIndent("", "  ")
        return encoder.Encode(data)
    
    case "yaml":
        encoder := yaml.NewEncoder(os.Stdout)
        return encoder.Encode(data)
    case "text":
        // For compatibility, text renders the full markdown too
        fmt.Print(renderMPCMarkdown(data))
        return nil
    default: // markdown
        fmt.Print(renderMPCMarkdown(data))
        return nil
    }

    return nil
}

func renderMPCMarkdown(data map[string]interface{}) string {
    var b strings.Builder
    title := fmt.Sprintf("%v", data["plan_name"])
    b.WriteString(fmt.Sprintf("# MPC Plan: %s\n\n", title))
    // Basic info
    b.WriteString("## Overview\n\n")
    if v := data["plan_id"]; v != nil { b.WriteString(fmt.Sprintf("- Plan ID: %v\n", v)) }
    if v := data["version"]; v != nil { b.WriteString(fmt.Sprintf("- Version: %v\n", v)) }
    if v := data["entry_node"]; v != nil { b.WriteString(fmt.Sprintf("- Entry Node: %v\n", v)) }
    if v := data["design_output"]; v != nil { b.WriteString(fmt.Sprintf("- Design Output: %v\n", v)) }
    if v := data["global_bpmn"]; v != nil { b.WriteString(fmt.Sprintf("- Global BPMN: %v\n", v)) }
    b.WriteString("\n")

    // Context
    if ctx, ok := data["context"].(map[string]interface{}); ok {
        b.WriteString("## Context\n\n")
        if v, ok := ctx["business_goal"].(string); ok && v != "" {
            b.WriteString("### Business Goal\n" + v + "\n\n")
        }
        if nfr, ok := ctx["non_functional_requirements"].([]interface{}); ok && len(nfr) > 0 {
            b.WriteString("### Non-Functional Requirements\n")
            for _, it := range nfr { b.WriteString("- "+fmt.Sprintf("%v", it)+"\n") }
            b.WriteString("\n")
        }
    }

    // Architecture
    if arch, ok := data["architecture"].(map[string]interface{}); ok {
        b.WriteString("## Architecture\n\n")
        if v, ok := arch["overview"].(string); ok && v != "" {
            b.WriteString("### Overview\n" + v + "\n\n")
        }
        if arr, ok := arch["constraints"].([]interface{}); ok && len(arr) > 0 {
            b.WriteString("### Constraints\n")
            for _, it := range arr { b.WriteString("- "+fmt.Sprintf("%v", it)+"\n") }
            b.WriteString("\n")
        }
        if adrs, ok := arch["adrs"].([]interface{}); ok {
            b.WriteString("### ADRs\n")
            for _, it := range adrs { b.WriteString("- "+fmt.Sprintf("%v", it)+"\n") }
            b.WriteString("\n")
        }
    }

    // Tooling
    if tooling, ok := data["tooling"].(map[string]interface{}); ok {
        b.WriteString("## Tooling\n\n")
        if v, ok := tooling["primary_language"].(string); ok && v != "" {
            b.WriteString("- Primary Language: "+v+"\n")
        }
        if arr, ok := tooling["secondary_languages"].([]interface{}); ok && len(arr) > 0 {
            b.WriteString("- Secondary Languages:\n")
            for _, it := range arr { b.WriteString("  - "+fmt.Sprintf("%v", it)+"\n") }
        }
        if arr, ok := tooling["frameworks"].([]interface{}); ok && len(arr) > 0 {
            b.WriteString("- Frameworks:\n")
            for _, it := range arr { b.WriteString("  - "+fmt.Sprintf("%v", it)+"\n") }
        }
        if cs, ok := tooling["coding_standards"].(map[string]interface{}); ok {
            b.WriteString("- Coding Standards:\n")
            if v, ok := cs["lint"].(string); ok { b.WriteString("  - Lint: "+v+"\n") }
            if v, ok := cs["formatting"].(string); ok { b.WriteString("  - Formatting: "+v+"\n") }
            if v, ok := cs["testing"].(string); ok { b.WriteString("  - Testing: "+v+"\n") }
        }
        b.WriteString("\n")
    }

    // Nodes
    if nodes, ok := data["nodes"].([]interface{}); ok && len(nodes) > 0 {
        b.WriteString("## Nodes\n\n")
        for _, n := range nodes {
            node, ok := n.(map[string]interface{})
            if !ok { continue }
            nid := fmt.Sprintf("%v", node["id"]) 
            b.WriteString(fmt.Sprintf("### %s\n\n", nid))
            if v := node["status"]; v != nil { b.WriteString(fmt.Sprintf("- Status: %v\n", v)) }
            if v, ok := node["materialization"].(float64); ok { b.WriteString(fmt.Sprintf("- Materialization: %.2f\n", v)) }
            if v, ok := node["description"].(string); ok && v != "" { b.WriteString("- Description: "+v+"\n") }
            if v, ok := node["detailed_description"].(string); ok && v != "" { b.WriteString("\n"+v+"\n") }
            if arr, ok := node["outputs"].([]interface{}); ok && len(arr) > 0 {
                b.WriteString("- Outputs:\n")
                for _, it := range arr { b.WriteString("  - "+fmt.Sprintf("%v", it)+"\n") }
            }
            if arr, ok := node["subtasks"].([]interface{}); ok && len(arr) > 0 {
                b.WriteString("- Subtasks:\n")
                for _, it := range arr {
                    if m, ok := it.(map[string]interface{}); ok {
                        desc := fmt.Sprintf("%v", m["description"]) 
                        comp := fmt.Sprintf("%v", m["completed"]) 
                        b.WriteString("  - "+desc+" (completed: "+comp+")\n")
                    }
                }
            }
            if arr, ok := node["acceptance_criteria"].([]interface{}); ok && len(arr) > 0 {
                b.WriteString("- Acceptance Criteria:\n")
                for _, it := range arr { b.WriteString("  - "+fmt.Sprintf("%v", it)+"\n") }
            }
            if v, ok := node["definition_of_done"].(string); ok && v != "" { b.WriteString("- Definition of Done: "+v+"\n") }
            if arr, ok := node["required_knowledge"].([]interface{}); ok && len(arr) > 0 {
                b.WriteString("- Required Knowledge:\n")
                for _, it := range arr { b.WriteString("  - "+fmt.Sprintf("%v", it)+"\n") }
            }
            if arts, ok := node["artifacts"].(map[string]interface{}); ok {
                b.WriteString("- Artifacts:\n")
                if v, ok := arts["bpmn"].(string); ok && v != "" { b.WriteString("  - BPMN: "+v+"\n") }
                if props, ok := arts["properties"].(map[string]interface{}); ok {
                    b.WriteString("  - Properties:\n")
                    for _, k := range []string{"invariants","states","rules","test_specs","state_properties","generators"} {
                        if v, ok := props[k].(string); ok && v != "" { b.WriteString("    - "+strings.Title(strings.ReplaceAll(k, "_", " "))+": "+v+"\n") }
                    }
                }
                if sch, ok := arts["schemas"].(map[string]interface{}); ok {
                    b.WriteString("  - Schemas:\n")
                    for _, k := range []string{"validation","transformations","contracts"} {
                        if v, ok := sch[k].(string); ok && v != "" { b.WriteString("    - "+strings.Title(k)+": "+v+"\n") }
                    }
                }
                if specs, ok := arts["specs"].(map[string]interface{}); ok {
                    b.WriteString("  - Specs:\n")
                    for _, k := range []string{"api","models","schemas"} {
                        if v, ok := specs[k].(string); ok && v != "" { b.WriteString("    - "+strings.Title(k)+": "+v+"\n") }
                    }
                }
                if v, ok := arts["spec"].(string); ok && v != "" { b.WriteString("  - Spec: "+v+"\n") }
                if tests, ok := arts["tests"].(map[string]interface{}); ok {
                    b.WriteString("  - Tests:\n")
                    for _, k := range []string{"property","deterministic","fuzz","contract","unit","integration","e2e"} {
                        if v, ok := tests[k].(string); ok && v != "" { b.WriteString("    - "+strings.ToUpper(k)+": "+v+"\n") }
                    }
                }
            }
            if arr, ok := node["downstream"].([]interface{}); ok && len(arr) > 0 {
                b.WriteString("- Downstream:\n")
                for _, it := range arr { b.WriteString("  - "+fmt.Sprintf("%v", it)+"\n") }
            }
            b.WriteString("\n")
        }
    }

    return b.String()
}

func summaryMPC(filename string) error {
	data, err := loadMPCFile(filename)
	if err != nil {
		return err
	}

	fmt.Println("MPC Plan Summary")
	fmt.Println(strings.Repeat("=", 40))
	fmt.Printf("Plan: %v\n", data["plan_name"])
	fmt.Printf("ID: %v\n", data["plan_id"])
	
	if context, ok := data["context"].(map[string]interface{}); ok {
		fmt.Printf("\nGoal: %v\n", context["business_goal"])
	}
	
	if nodes, ok := data["nodes"].([]interface{}); ok {
		fmt.Printf("\nTotal Nodes: %d\n", len(nodes))
		
		// Count by status
		statusCounts := make(map[string]int)
		totalMat := 0.0
		for _, n := range nodes {
			if node, ok := n.(map[string]interface{}); ok {
				status := fmt.Sprintf("%v", node["status"])
				statusCounts[status]++
				
				if mat, ok := node["materialization"].(float64); ok {
					totalMat += mat
				}
			}
		}
		
		fmt.Println("\nStatus Distribution:")
		for status, count := range statusCounts {
			fmt.Printf("  %s: %d\n", status, count)
		}
		
		if len(nodes) > 0 {
			fmt.Printf("\nAverage Materialization: %.2f\n", totalMat/float64(len(nodes)))
		}
	}
	
	fmt.Printf("\nEntry Node: %v\n", data["entry_node"])
	
	return nil
}

func isArtifactDefined(artifact interface{}) bool {
	if artifact == nil {
		return false
	}
	
	// Check if it's an empty string (considered defined)
	if _, ok := artifact.(string); ok {
		return true // Empty string is valid - means no artifact needed
	}
	
	// Check if it's an object with properties
	if obj, ok := artifact.(map[string]interface{}); ok {
		return len(obj) >= 0 // Empty object is valid
	}
	
	return false
}

func isEmptyArray(value interface{}) bool {
	if arr, ok := value.([]interface{}); ok {
		return len(arr) == 0
	}
	return false
}

func getNextAction(node map[string]interface{}) string {
	artifacts, hasArtifacts := node["artifacts"].(map[string]interface{})
	
	// If no artifacts property exists at all
	if !hasArtifacts {
		return "Define or Decline BPMN Artifact Generation"
	}
	
	// Check BPMN artifact
	bpmn, hasBpmn := artifacts["bpmn"]
	if !hasBpmn || !isArtifactDefined(bpmn) {
		return "Define or Decline BPMN Artifact Generation"
	}
	
	// Check Schema artifacts
	schemas, hasSchemas := artifacts["schemas"]
	if !hasSchemas || !isArtifactDefined(schemas) {
		return "Define or Decline Schema Artifact Generation"
	}
	
	// Check Spec artifacts
	specs, hasSpecs := artifacts["specs"] 
	if !hasSpecs || !isArtifactDefined(specs) {
		return "Define or Decline Spec Artifact Generation"
	}
	
	// All artifacts are defined or empty
	return "Ready To Implement"
}

type NodeStatus struct {
	Node   map[string]interface{}
	Action string
}

func discoverMPC(filename string) error {
	data, err := loadMPCFile(filename)
	if err != nil {
		return err
	}

	// Check for global BPMN
	_, hasBpmn := data["global_bpmn"]
	if !hasBpmn {
		fmt.Println("This MPC file is missing the global BPMN configuration. If global BPMN is required, then generate it. Otherwise, set it to an empty string.")
		return nil
	}

	// Check for global ADRs
	architecture, hasArch := data["architecture"].(map[string]interface{})
	if hasArch {
		_, hasAdrs := architecture["adrs"]
		if !hasAdrs {
			fmt.Println("This MPC file is missing the global ADR array. If global ADR is required, then generate it. Otherwise, set it to an empty array.")
			return nil
		}
	}

	fmt.Println("Phase 4 Node Discovery - Artifact Readiness Check")
	fmt.Println(strings.Repeat("=", 55))
	
	nodes, ok := data["nodes"].([]interface{})
	if !ok {
		fmt.Println("No nodes found")
		return nil
	}
	
	var readyToImplement []NodeStatus
	var needBpmn []NodeStatus
	var needSchemas []NodeStatus
	var needSpecs []NodeStatus
	var blockedNodes []map[string]interface{}
	completedCount := 0
	
	for _, n := range nodes {
		if node, ok := n.(map[string]interface{}); ok {
			status := strings.ToLower(fmt.Sprintf("%v", node["status"]))
			switch status {
			case "ready", "available", "specified":
				action := getNextAction(node)
				nodeStatus := NodeStatus{Node: node, Action: action}
				
				switch action {
				case "Ready To Implement":
					readyToImplement = append(readyToImplement, nodeStatus)
				case "Define or Decline BPMN Artifact Generation":
					needBpmn = append(needBpmn, nodeStatus)
				case "Define or Decline Schema Artifact Generation":
					needSchemas = append(needSchemas, nodeStatus)
				case "Define or Decline Spec Artifact Generation":
					needSpecs = append(needSpecs, nodeStatus)
				}
			case "blocked":
				blockedNodes = append(blockedNodes, node)
			case "completed":
				completedCount++
			}
		}
	}
	
	// Display results grouped by readiness status
	if len(readyToImplement) > 0 {
		fmt.Printf("\n🚀 Ready To Implement (%d):\n", len(readyToImplement))
		for _, ns := range readyToImplement {
			node := ns.Node
			mat := 0.0
			if m, ok := node["materialization"].(float64); ok {
				mat = m
			}
			desc := fmt.Sprintf("%v", node["description"])
			if len(desc) > 45 {
				desc = desc[:45] + "..."
			}
			fmt.Printf("  ✅ %-25s (mat: %.1f) - %s\n", node["id"], mat, desc)
		}
	}
	
	if len(needBpmn) > 0 {
		fmt.Printf("\n📋 Need BPMN Definition (%d):\n", len(needBpmn))
		for _, ns := range needBpmn {
			node := ns.Node
			fmt.Printf("  🔄 %-25s - %s\n", node["id"], ns.Action)
		}
	}
	
	if len(needSchemas) > 0 {
		fmt.Printf("\n📐 Need Schema Definition (%d):\n", len(needSchemas))
		for _, ns := range needSchemas {
			node := ns.Node
			fmt.Printf("  🔄 %-25s - %s\n", node["id"], ns.Action)
		}
	}
	
	if len(needSpecs) > 0 {
		fmt.Printf("\n📋 Need Spec Definition (%d):\n", len(needSpecs))
		for _, ns := range needSpecs {
			node := ns.Node
			fmt.Printf("  🔄 %-25s - %s\n", node["id"], ns.Action)
		}
	}
	
	if len(blockedNodes) > 0 {
		fmt.Printf("\n🚫 Blocked Nodes (%d):\n", len(blockedNodes))
		for i, node := range blockedNodes {
			if i >= 5 {
				fmt.Printf("  ... and %d more\n", len(blockedNodes)-5)
				break
			}
			fmt.Printf("  ✗ %v\n", node["id"])
		}
	}
	
	if completedCount > 0 {
		fmt.Printf("\n✅ Completed: %d nodes\n", completedCount)
	}
	
	if len(readyToImplement) == 0 && len(needBpmn) == 0 && len(needSchemas) == 0 && len(needSpecs) == 0 && len(blockedNodes) == 0 {
		fmt.Println("\nNo discoverable nodes found. All nodes may be completed.")
	}
	
	return nil
}

func nodeMPC(filename string, nodeID string) error {
	data, err := loadMPCFile(filename)
	if err != nil {
		return err
	}

	nodes, ok := data["nodes"].([]interface{})
	if !ok {
		return fmt.Errorf("no nodes found")
	}
	
	var targetNode map[string]interface{}
	for _, n := range nodes {
		if node, ok := n.(map[string]interface{}); ok {
			if node["id"] == nodeID {
				targetNode = node
				break
			}
		}
	}
	
	if targetNode == nil {
		return fmt.Errorf("node not found: %s", nodeID)
	}
	
	fmt.Printf("Node Details: %s\n", nodeID)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Status: %v\n", targetNode["status"])
	fmt.Printf("Materialization: %v\n", targetNode["materialization"])
	fmt.Printf("\nDescription: %v\n", targetNode["description"])
	fmt.Printf("\nDetailed Description:\n%v\n", targetNode["detailed_description"])
	
	if subtasks, ok := targetNode["subtasks"].([]interface{}); ok {
		fmt.Printf("\nSubtasks (%d):\n", len(subtasks))
		for _, task := range subtasks {
			if t, ok := task.(map[string]interface{}); ok {
				fmt.Printf("  • %v\n", t["description"])
			} else {
				fmt.Printf("  • %v\n", task)
			}
		}
	}
	
	if criteria, ok := targetNode["acceptance_criteria"].([]interface{}); ok {
		fmt.Printf("\nAcceptance Criteria (%d):\n", len(criteria))
		for _, c := range criteria {
			fmt.Printf("  ✓ %v\n", c)
		}
	}
	
	if downstream, ok := targetNode["downstream"].([]interface{}); ok {
		fmt.Printf("\nDownstream Dependencies (%d):\n", len(downstream))
		for _, d := range downstream {
			fmt.Printf("  → %v\n", d)
		}
	}
	
	if artifacts, ok := targetNode["artifacts"].(map[string]interface{}); ok {
		fmt.Println("\nArtifacts:")
		for key, value := range artifacts {
			if nested, ok := value.(map[string]interface{}); ok {
				fmt.Printf("  %s:\n", key)
				for k, v := range nested {
					fmt.Printf("    - %s: %v\n", k, v)
				}
			} else {
				fmt.Printf("  %s: %v\n", key, value)
			}
		}
	}
	
	return nil
}

func generateMPC(planName string, language string) error {
	// Create a minimal MPC structure based on the minimal-mpc.yaml example
	mpc := map[string]interface{}{
		"version":       "0.4",
		"plan_id":       strings.ToLower(strings.ReplaceAll(planName, " ", "-")),
		"plan_name":     planName,
		"design_output": "",
		"context": map[string]interface{}{
			"business_goal": "Define the business goal for " + planName,
		},
		"architecture": map[string]interface{}{
			"overview": "Define the architecture overview",
		},
		"tooling": map[string]interface{}{
			"primary_language": language,
		},
		"entry_node": "initial-node",
		"nodes": []map[string]interface{}{
			{
				"id":             "initial-node",
				"status":         "Ready",
				"materialization": 1.0,
				"description":    "Placeholder node - define the first task",
				"outputs":        []string{},
				"downstream":     []string{},
			},
		},
	}

	// Encode to YAML and output to stdout
	encoder := yaml.NewEncoder(os.Stdout)
	encoder.SetIndent(2)
	if err := encoder.Encode(mpc); err != nil {
		return fmt.Errorf("failed to encode YAML: %v", err)
	}

	return nil
}
