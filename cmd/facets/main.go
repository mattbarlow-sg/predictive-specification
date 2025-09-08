package facets

import (
    "encoding/json"
    "fmt"
    "io/ioutil"
    "os"
    "path/filepath"
    "sort"
    "strings"

    "github.com/spf13/cobra"
    "github.com/xeipuuv/gojsonschema"
    "gopkg.in/yaml.v3"
)

var rootCmd = &cobra.Command{
    Use:   "facets",
    Short: "Project Facets catalog tools",
    Long:  "Validate, render, and generate Project Facets catalogs using the repository schema.",
}

var validateCmd = &cobra.Command{
    Use:   "validate <file>",
    Short: "Validate a Facets catalog against the schema",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        return validateFacets(args[0])
    },
}

var renderCmd = &cobra.Command{
    Use:   "render <file> [format]",
    Short: "Render Facets (markdown, yaml, json, text)",
    Args:  cobra.RangeArgs(1, 2),
    RunE: func(cmd *cobra.Command, args []string) error {
        format := "markdown"
        if len(args) > 1 {
            format = strings.ToLower(args[1])
        }
        return renderFacets(args[0], format)
    },
}

var generateCmd = &cobra.Command{
    Use:   "generate <project> [status]",
    Short: "Generate a minimal Facets catalog YAML file",
    Args:  cobra.RangeArgs(1, 2),
    RunE: func(cmd *cobra.Command, args []string) error {
        status := "skeleton"
        if len(args) > 1 {
            status = args[1]
        }
        return generateFacets(args[0], status)
    },
}

// Execute runs the facets command with the given arguments
func Execute(args []string) error {
    rootCmd.AddCommand(validateCmd)
    rootCmd.AddCommand(renderCmd)
    rootCmd.AddCommand(generateCmd)

    rootCmd.SetArgs(args)
    return rootCmd.Execute()
}

func schemaPathFacets(baseExe string) string {
    candidates := []string{
        filepath.Join("schemas", "facets.json"),
        filepath.Join(filepath.Dir(baseExe), "..", "..", "schemas", "facets.json"),
    }
    for _, c := range candidates {
        abs, _ := filepath.Abs(c)
        if _, err := os.Stat(abs); err == nil {
            return abs
        }
    }
    // Fallback to the last candidate even if it may not exist; caller will check
    return candidates[len(candidates)-1]
}

// loadFacetsFile reads JSON or YAML into a generic map
func loadFacetsFile(filename string) (map[string]interface{}, error) {
    data, err := ioutil.ReadFile(filename)
    if err != nil {
        return nil, fmt.Errorf("failed to read file: %v", err)
    }

    var obj map[string]interface{}
    if json.Unmarshal(data, &obj) == nil {
        return obj, nil
    }
    if err := yaml.Unmarshal(data, &obj); err != nil {
        return nil, fmt.Errorf("failed to parse JSON or YAML: %v", err)
    }
    return obj, nil
}

func validateFacets(filename string) error {
    obj, err := loadFacetsFile(filename)
    if err != nil {
        return err
    }

    // Basic presence checks for quick feedback
    requiredTop := []string{"project", "facets"}
    var missing []string
    for _, k := range requiredTop {
        if _, ok := obj[k]; !ok {
            missing = append(missing, k)
        }
    }
    if len(missing) > 0 {
        fmt.Printf("✗ Invalid Facets: missing required fields: %v\n", missing)
        return fmt.Errorf("validation failed")
    }

    // Check facet keys existence (not full validation of contents here)
    neededFacets := []string{
        "domain_intent", "data_semantics", "types_contracts", "core_logic", "interfaces_surfaces",
        "experience_ui", "integration_orchestration", "quality_evidence", "reliability_performance",
        "security_safety", "delivery_environments", "observability_ops",
    }
    if facets, ok := obj["facets"].(map[string]interface{}); ok {
        for _, k := range neededFacets {
            if _, ok := facets[k]; !ok {
                missing = append(missing, "facets."+k)
            }
        }
    } else {
        fmt.Println("✗ Invalid Facets: 'facets' must be an object")
        return fmt.Errorf("validation failed")
    }

    if len(missing) > 0 {
        fmt.Printf("✗ Invalid Facets: missing required fields: %v\n", missing)
        return fmt.Errorf("validation failed")
    }

    // Schema validation if available
    sp := schemaPathFacets(os.Args[0])
    if _, err := os.Stat(sp); err == nil {
        schemaLoader := gojsonschema.NewReferenceLoader("file://" + sp)
        jsonData, _ := json.Marshal(obj)
        documentLoader := gojsonschema.NewBytesLoader(jsonData)
        result, err := gojsonschema.Validate(schemaLoader, documentLoader)
        if err != nil {
            fmt.Printf("⚠ Schema validation error: %v\n", err)
        } else if !result.Valid() {
            fmt.Println("✗ Schema validation failed:")
            for _, e := range result.Errors() {
                fmt.Printf("  - %s\n", e)
            }
            return fmt.Errorf("schema validation failed")
        }
    }

    fmt.Println("✓ Facets file structure is valid")
    fmt.Printf("  Project: %v\n", obj["project"])
    if v := obj["status"]; v != nil { fmt.Printf("  Status: %v\n", v) }
    if v := obj["version"]; v != nil { fmt.Printf("  Version: %v\n", v) }
    return nil
}

func renderFacets(filename string, format string) error {
    obj, err := loadFacetsFile(filename)
    if err != nil {
        return err
    }

    switch format {
    case "json":
        enc := json.NewEncoder(os.Stdout)
        enc.SetIndent("", "  ")
        return enc.Encode(obj)
    case "yaml":
        enc := yaml.NewEncoder(os.Stdout)
        return enc.Encode(obj)
    case "text":
        // render a concise text summary
        fmt.Print(renderFacetsMarkdown(obj))
        return nil
    default: // markdown
        fmt.Print(renderFacetsMarkdown(obj))
        return nil
    }
}

func renderFacetsMarkdown(obj map[string]interface{}) string {
    var b strings.Builder
    title := fmt.Sprintf("%v", obj["project"])
    if strings.TrimSpace(title) == "" { title = "Project Facets" }
    b.WriteString(fmt.Sprintf("# Facets Catalog: %s\n\n", title))

    // Overview
    b.WriteString("## Overview\n\n")
    if v := obj["description"]; v != nil { b.WriteString(fmt.Sprintf("- Description: %v\n", v)) }
    if v := obj["owner"]; v != nil { b.WriteString(fmt.Sprintf("- Owner: %v\n", v)) }
    if v := obj["status"]; v != nil { b.WriteString(fmt.Sprintf("- Status: %v\n", v)) }
    if v := obj["version"]; v != nil { b.WriteString(fmt.Sprintf("- Version: %v\n", v)) }
    if arr, ok := obj["tags"].([]interface{}); ok && len(arr) > 0 {
        b.WriteString("- Tags: ")
        tags := make([]string, 0, len(arr))
        for _, t := range arr { tags = append(tags, fmt.Sprintf("%v", t)) }
        sort.Strings(tags)
        b.WriteString(strings.Join(tags, ", ") + "\n")
    }
    b.WriteString("\n")

    // Facets summary
    if f, ok := obj["facets"].(map[string]interface{}); ok {
        b.WriteString("## Facets\n\n")
        // stable order
        keys := make([]string, 0, len(f))
        for k := range f { keys = append(keys, k) }
        sort.Strings(keys)
        for _, k := range keys {
            if facet, ok := f[k].(map[string]interface{}); ok {
                state := fmt.Sprintf("%v", facet["state"])
                b.WriteString(fmt.Sprintf("### %s\n\n- State: %s\n", k, state))
                // Owners
                if arr, ok := facet["owners"].([]interface{}); ok && len(arr) > 0 {
                    owners := make([]string, 0, len(arr))
                    for _, o := range arr { owners = append(owners, fmt.Sprintf("%v", o)) }
                    b.WriteString("- Owners: " + strings.Join(owners, ", ") + "\n")
                }
                // Notes (truncate for brevity)
                if v, ok := facet["notes"].(string); ok && strings.TrimSpace(v) != "" {
                    s := v
                    if len(s) > 160 { s = s[:157] + "..." }
                    b.WriteString("- Notes: " + s + "\n")
                }
                b.WriteString("\n")
            } else {
                // Non-object facet value
                b.WriteString(fmt.Sprintf("### %s\n\n- Value: %v\n\n", k, f[k]))
            }
        }
    }

    // Golden Path
    if gp, ok := obj["golden_path"].(map[string]interface{}); ok {
        b.WriteString("## Golden Path\n\n")
        if v, ok := gp["narrative"].(string); ok && v != "" {
            b.WriteString(v + "\n\n")
        }
    }

    return b.String()
}

func generateFacets(project string, status string) error {
    // Minimal catalog aligned with facets.ts minimalExample
    doc := map[string]interface{}{
        "project": project,
        "status":  status,
        "facets": map[string]interface{}{
            "domain_intent":            map[string]interface{}{"state": "wip"},
            "data_semantics":           map[string]interface{}{"state": "wip"},
            "types_contracts":          map[string]interface{}{"state": "wip"},
            "core_logic":               map[string]interface{}{"state": "wip"},
            "interfaces_surfaces":      map[string]interface{}{"state": "wip"},
            "experience_ui":            map[string]interface{}{"state": "wip"},
            "integration_orchestration": map[string]interface{}{"state": "planned"},
            "quality_evidence":         map[string]interface{}{"state": "wip"},
            "reliability_performance":  map[string]interface{}{"state": "planned"},
            "security_safety":          map[string]interface{}{"state": "planned"},
            "delivery_environments":    map[string]interface{}{"state": "wip"},
            "observability_ops":        map[string]interface{}{"state": "planned"},
        },
    }

    enc := yaml.NewEncoder(os.Stdout)
    enc.SetIndent(2)
    if err := enc.Encode(doc); err != nil {
        return fmt.Errorf("failed to encode YAML: %v", err)
    }
    return nil
}
