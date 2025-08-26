package bpmn

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io/ioutil"
    "os"
    "path/filepath"
    "regexp"
    "sort"
    "strings"

    "github.com/spf13/cobra"
    "github.com/xeipuuv/gojsonschema"
    "gopkg.in/yaml.v3"
)

var rootCmd = &cobra.Command{
    Use:   "bpmn",
    Short: "BPMN (Business Process Model and Notation) tools",
    Long:  "Validate and render BPMN process definitions using the project schemas.",
}

var validateCmd = &cobra.Command{
    Use:   "validate <file>",
    Short: "Validate a BPMN file against the schema",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        return validateBPMN(args[0])
    },
}

var renderCmd = &cobra.Command{
    Use:   "render <file> [format]",
    Short: "Render BPMN in markdown, mermaid, json, yaml, or text",
    Args:  cobra.RangeArgs(1, 2),
    RunE: func(cmd *cobra.Command, args []string) error {
        format := "markdown"
        if len(args) > 1 {
            format = strings.ToLower(args[1])
        }
        out, _ := cmd.Flags().GetString("output")
        return renderBPMN(args[0], format, out)
    },
}

// Execute runs the BPMN command with the provided args
func Execute(args []string) error {
    renderCmd.Flags().StringP("output", "o", "", "Output file path (optional)")
    rootCmd.AddCommand(validateCmd)
    rootCmd.AddCommand(renderCmd)

    rootCmd.SetArgs(args)
    return rootCmd.Execute()
}

// loadBPMNFile reads JSON or YAML into a generic map
func loadBPMNFile(filename string) (map[string]interface{}, error) {
    data, err := ioutil.ReadFile(filename)
    if err != nil {
        return nil, fmt.Errorf("failed to read file: %v", err)
    }

    var obj map[string]interface{}
    // Try JSON first for stricter parsing
    if json.Unmarshal(data, &obj) == nil {
        return obj, nil
    }
    // Fallback to YAML
    if err := yaml.Unmarshal(data, &obj); err != nil {
        return nil, fmt.Errorf("failed to parse JSON or YAML: %v", err)
    }
    return obj, nil
}

func schemaPathBPMN(baseExe string) string {
    candidates := []string{
        filepath.Join("schemas", "bpmn-combined.json"),
        filepath.Join(filepath.Dir(baseExe), "..", "..", "schemas", "bpmn-combined.json"),
    }
    for _, c := range candidates {
        abs, _ := filepath.Abs(c)
        if _, err := os.Stat(abs); err == nil {
            return abs
        }
    }
    return candidates[len(candidates)-1]
}

func validateBPMN(filename string) error {
    obj, err := loadBPMNFile(filename)
    if err != nil {
        return err
    }

    // Basic presence checks for fast feedback
    proc, ok := obj["process"].(map[string]interface{})
    if !ok {
        fmt.Println("✗ Invalid BPMN: missing 'process' object")
        return fmt.Errorf("validation failed")
    }
    required := []string{"id", "name", "elements"}
    var missing []string
    for _, k := range required {
        if _, ok := proc[k]; !ok {
            missing = append(missing, "process."+k)
        }
    }
    if len(missing) > 0 {
        fmt.Printf("✗ Invalid BPMN: missing required fields: %v\n", missing)
        return fmt.Errorf("validation failed")
    }

    // JSON Schema validation (if schema available)
    sp := schemaPathBPMN(os.Args[0])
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

    fmt.Println("✓ BPMN file structure is valid")
    fmt.Printf("  ID: %v\n", proc["id"])
    fmt.Printf("  Name: %v\n", proc["name"])

    if el, ok := proc["elements"].(map[string]interface{}); ok {
        // counts for insight
        counts := map[string]int{}
        for _, k := range []string{"events", "activities", "gateways", "sequenceFlows"} {
            if arr, ok := el[k].([]interface{}); ok {
                counts[k] = len(arr)
            }
        }
        keys := make([]string, 0, len(counts))
        for k := range counts { keys = append(keys, k) }
        sort.Strings(keys)
        for _, k := range keys {
            fmt.Printf("  %s: %d\n", k, counts[k])
        }
    }
    return nil
}

func renderBPMN(filename string, format string, out string) error {
    obj, err := loadBPMNFile(filename)
    if err != nil {
        return err
    }

    var buf bytes.Buffer
    switch format {
    case "json":
        enc := json.NewEncoder(&buf)
        enc.SetIndent("", "  ")
        if err := enc.Encode(obj); err != nil { return err }
    case "yaml":
        enc := yaml.NewEncoder(&buf)
        if err := enc.Encode(obj); err != nil { return err }
    case "text":
        buf.WriteString(renderBPMNMarkdown(obj)) // simple text is markdown without headers
    case "mermaid":
        s, err := renderBPMNMermaid(obj)
        if err != nil { return err }
        buf.WriteString(s)
    default: // markdown
        buf.WriteString(renderBPMNMarkdown(obj))
    }

    if out != "" {
        if err := ioutil.WriteFile(out, buf.Bytes(), 0644); err != nil {
            return fmt.Errorf("failed to write output: %v", err)
        }
        return nil
    }
    _, err = os.Stdout.Write(buf.Bytes())
    return err
}

func renderBPMNMarkdown(obj map[string]interface{}) string {
    var b strings.Builder
    proc, _ := obj["process"].(map[string]interface{})
    title := "BPMN Process"
    if proc != nil {
        if n, ok := proc["name"].(string); ok && n != "" { title = n }
    }
    b.WriteString(fmt.Sprintf("# %s\n\n", title))
    if proc != nil {
        b.WriteString("## Overview\n\n")
        if v := proc["id"]; v != nil { b.WriteString(fmt.Sprintf("- ID: %v\n", v)) }
        if v := proc["processType"]; v != nil { b.WriteString(fmt.Sprintf("- Type: %v\n", v)) }
        if v := proc["isExecutable"]; v != nil { b.WriteString(fmt.Sprintf("- Executable: %v\n", v)) }
        b.WriteString("\n")

        if el, ok := proc["elements"].(map[string]interface{}); ok {
            // Events
            if arr, ok := el["events"].([]interface{}); ok && len(arr) > 0 {
                b.WriteString("## Events\n\n")
                for _, it := range arr {
                    if m, ok := it.(map[string]interface{}); ok {
                        id := fmt.Sprintf("%v", m["id"]) 
                        name := fmt.Sprintf("%v", m["name"]) 
                        typ := fmt.Sprintf("%v", m["type"]) 
                        b.WriteString(fmt.Sprintf("- %s (%s) — %s\n", id, typ, name))
                    }
                }
                b.WriteString("\n")
            }
            // Activities
            if arr, ok := el["activities"].([]interface{}); ok && len(arr) > 0 {
                b.WriteString("## Activities\n\n")
                for _, it := range arr {
                    if m, ok := it.(map[string]interface{}); ok {
                        id := fmt.Sprintf("%v", m["id"]) 
                        name := fmt.Sprintf("%v", m["name"]) 
                        typ := fmt.Sprintf("%v", m["type"]) 
                        b.WriteString(fmt.Sprintf("- %s (%s) — %s\n", id, typ, name))
                    }
                }
                b.WriteString("\n")
            }
            // Gateways
            if arr, ok := el["gateways"].([]interface{}); ok && len(arr) > 0 {
                b.WriteString("## Gateways\n\n")
                for _, it := range arr {
                    if m, ok := it.(map[string]interface{}); ok {
                        id := fmt.Sprintf("%v", m["id"]) 
                        name := fmt.Sprintf("%v", m["name"]) 
                        typ := fmt.Sprintf("%v", m["type"]) 
                        b.WriteString(fmt.Sprintf("- %s (%s) — %s\n", id, typ, name))
                    }
                }
                b.WriteString("\n")
            }
            // Flows
            if arr, ok := el["sequenceFlows"].([]interface{}); ok && len(arr) > 0 {
                b.WriteString("## Sequence Flows\n\n")
                for _, it := range arr {
            if m, ok := it.(map[string]interface{}); ok {
                id := fmt.Sprintf("%v", m["id"]) 
                src := fmt.Sprintf("%v", m["sourceRef"]) 
                dst := fmt.Sprintf("%v", m["targetRef"]) 
                var nameStr string
                if v, ok := m["name"].(string); ok && strings.TrimSpace(v) != "" { nameStr = v }
                label := nameStr
                if ce, ok := m["conditionExpression"].(map[string]interface{}); ok {
                    if body, ok := ce["body"].(string); ok && body != "" {
                        if label != "" {
                            label = label + " | " + body
                        } else {
                            label = body
                        }
                    }
                }
                if label != "" {
                    b.WriteString(fmt.Sprintf("- %s: %s → %s (%s)\n", id, src, dst, label))
                } else {
                    b.WriteString(fmt.Sprintf("- %s: %s → %s\n", id, src, dst))
                }
            }
                }
                b.WriteString("\n")
            }
        }
    }
    return b.String()
}

func renderBPMNMermaid(obj map[string]interface{}) (string, error) {
    proc, ok := obj["process"].(map[string]interface{})
    if !ok {
        return "", fmt.Errorf("invalid BPMN: missing process")
    }
    els, ok := proc["elements"].(map[string]interface{})
    if !ok {
        return "", fmt.Errorf("invalid BPMN: missing process.elements")
    }

    // Build node registry
    type node struct{ id, label, kind string }
    nodes := map[string]node{}

    if arr, ok := els["events"].([]interface{}); ok {
        for _, it := range arr {
            if m, ok := it.(map[string]interface{}); ok {
                id := fmt.Sprintf("%v", m["id"]) 
                name := fmt.Sprintf("%v", m["name"]) 
                typ := fmt.Sprintf("%v", m["type"]) 
                if name == "<nil>" { name = id }
                nodes[id] = node{id: id, label: name, kind: "event:" + typ}
            }
        }
    }
    if arr, ok := els["activities"].([]interface{}); ok {
        for _, it := range arr {
            if m, ok := it.(map[string]interface{}); ok {
                id := fmt.Sprintf("%v", m["id"]) 
                name := fmt.Sprintf("%v", m["name"]) 
                typ := fmt.Sprintf("%v", m["type"]) 
                if name == "<nil>" || strings.TrimSpace(name) == "" { name = id }
                nodes[id] = node{id: id, label: name, kind: "activity:" + typ}
            }
        }
    }
    if arr, ok := els["gateways"].([]interface{}); ok {
        for _, it := range arr {
            if m, ok := it.(map[string]interface{}); ok {
                id := fmt.Sprintf("%v", m["id"]) 
                name := fmt.Sprintf("%v", m["name"]) 
                typ := fmt.Sprintf("%v", m["type"]) 
                if name == "<nil>" || strings.TrimSpace(name) == "" { name = typ }
                nodes[id] = node{id: id, label: name, kind: "gateway:" + typ}
            }
        }
    }

    // Mermaid header
    var b strings.Builder
    b.WriteString("flowchart LR\n")
    b.WriteString("  %% Nodes\n")

    // Helper to sanitize labels
    sanitize := func(s string) string {
        s = strings.ReplaceAll(s, "\n", " ")
        s = strings.ReplaceAll(s, "|", "/")
        s = strings.TrimSpace(s)
        // Limit label length to avoid huge diagrams
        if len(s) > 80 { s = s[:77] + "..." }
        return s
    }

    // Node lines by kind for some grouping
    ids := make([]string, 0, len(nodes))
    for id := range nodes { ids = append(ids, id) }
    sort.Strings(ids)
    for _, id := range ids {
        n := nodes[id]
        label := sanitize(n.label)
        switch {
        case strings.HasPrefix(n.kind, "event:startEvent"):
            b.WriteString(fmt.Sprintf("  %s((%s))\n", id, escapeMermaidText(label)))
        case strings.HasPrefix(n.kind, "event:endEvent"):
            b.WriteString(fmt.Sprintf("  %s(((%s)))\n", id, escapeMermaidText(label)))
        case strings.HasPrefix(n.kind, "event:"):
            b.WriteString(fmt.Sprintf("  %s(%s)\n", id, escapeMermaidText(label)))
        case strings.HasPrefix(n.kind, "gateway:"):
            b.WriteString(fmt.Sprintf("  %s{%s}\n", id, escapeMermaidText(label)))
        default: // activities
            b.WriteString(fmt.Sprintf("  %s[%s]\n", id, escapeMermaidText(label)))
        }
    }

    // Flows
    b.WriteString("\n  %% Sequence Flows\n")
    if arr, ok := els["sequenceFlows"].([]interface{}); ok {
        for _, it := range arr {
            if m, ok := it.(map[string]interface{}); ok {
                src := fmt.Sprintf("%v", m["sourceRef"]) 
                dst := fmt.Sprintf("%v", m["targetRef"]) 
                name := ""
                if v, ok := m["name"].(string); ok { name = v }
                if ce, ok := m["conditionExpression"].(map[string]interface{}); ok {
                    if body, ok := ce["body"].(string); ok && strings.TrimSpace(body) != "" {
                        if name != "" { name = name + " | " + body } else { name = body }
                    }
                }
                if _, ok := nodes[src]; !ok { continue }
                if _, ok := nodes[dst]; !ok { continue }
                if name != "" {
                    b.WriteString(fmt.Sprintf("  %s --|%s|--> %s\n", src, escapeMermaidEdgeLabel(name), dst))
                } else {
                    b.WriteString(fmt.Sprintf("  %s --> %s\n", src, dst))
                }
            }
        }
    }

    return b.String(), nil
}

// escapeMermaidText makes labels safe for Mermaid nodes
func escapeMermaidText(s string) string {
    // Mermaid allows a subset; escape brackets and quotes
    s = strings.ReplaceAll(s, "[", "(")
    s = strings.ReplaceAll(s, "]", ")")
    s = strings.ReplaceAll(s, "{", "(")
    s = strings.ReplaceAll(s, "}", ")")
    s = strings.ReplaceAll(s, "\"", "'")
    return s
}

var edgeLabelCleaner = regexp.MustCompile(`[^a-zA-Z0-9 _./:+=,!?@#%&()\-]`)

func escapeMermaidEdgeLabel(s string) string {
    s = strings.TrimSpace(s)
    if len(s) > 60 { s = s[:57] + "..." }
    s = edgeLabelCleaner.ReplaceAllString(s, "")
    return s
}
