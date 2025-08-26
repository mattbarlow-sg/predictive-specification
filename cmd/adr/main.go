package adr

import (
    "bytes"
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
    Use:   "adr",
    Short: "ADR (Architecture Decision Record) tools",
    Long:  "Validate and render Architecture Decision Records using the project schema.",
}

var validateCmd = &cobra.Command{
    Use:   "validate <file>",
    Short: "Validate an ADR file against the schema",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        return validateADR(args[0])
    },
}

var renderCmd = &cobra.Command{
    Use:   "render <file> [format]",
    Short: "Render ADR in markdown, json, yaml, or text",
    Args:  cobra.RangeArgs(1, 2),
    RunE: func(cmd *cobra.Command, args []string) error {
        format := "markdown"
        if len(args) > 1 {
            format = strings.ToLower(args[1])
        }
        out, _ := cmd.Flags().GetString("output")
        return renderADR(args[0], format, out)
    },
}

// Execute runs the ADR command with the provided args
func Execute(args []string) error {
    // register subcommands
    renderCmd.Flags().StringP("output", "o", "", "Output file path (optional)")
    rootCmd.AddCommand(validateCmd)
    rootCmd.AddCommand(renderCmd)

    rootCmd.SetArgs(args)
    return rootCmd.Execute()
}

// loadADRFile reads JSON or YAML into a generic map
func loadADRFile(filename string) (map[string]interface{}, error) {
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

func schemaPathADR(baseExe string) string {
    // Try common locations: CWD and relative to executable like mpc
    candidates := []string{
        filepath.Join("schemas", "adr.json"),
        filepath.Join(filepath.Dir(baseExe), "..", "..", "schemas", "adr.json"),
    }
    for _, c := range candidates {
        abs, _ := filepath.Abs(c)
        if _, err := os.Stat(abs); err == nil {
            return abs
        }
    }
    return candidates[len(candidates)-1]
}

func validateADR(filename string) error {
    adr, err := loadADRFile(filename)
    if err != nil {
        return err
    }

    // Basic presence checks for key fields to give fast feedback
    required := []string{"id", "title", "status", "date", "context", "decision", "consequences"}
    var missing []string
    for _, k := range required {
        if _, ok := adr[k]; !ok {
            missing = append(missing, k)
        }
    }
    if len(missing) > 0 {
        fmt.Printf("✗ Invalid ADR: missing required fields: %v\n", missing)
        return fmt.Errorf("validation failed")
    }

    // Schema validation if schema file is available
    sp := schemaPathADR(os.Args[0])
    if _, err := os.Stat(sp); err == nil {
        schemaLoader := gojsonschema.NewReferenceLoader("file://" + sp)
        jsonData, _ := json.Marshal(adr)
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

    fmt.Println("✓ ADR file structure is valid")
    fmt.Printf("  ID: %v\n", adr["id"])
    fmt.Printf("  Title: %v\n", adr["title"])
    fmt.Printf("  Status: %v\n", adr["status"])
    fmt.Printf("  Date: %v\n", adr["date"])
    return nil
}

// Removed custom validation shims in favor of direct gojsonschema usage

func renderADR(filename string, format string, out string) error {
    adr, err := loadADRFile(filename)
    if err != nil {
        return err
    }

    var buf bytes.Buffer
    switch format {
    case "json":
        enc := json.NewEncoder(&buf)
        enc.SetIndent("", "  ")
        if err := enc.Encode(adr); err != nil {
            return err
        }
    case "yaml":
        enc := yaml.NewEncoder(&buf)
        if err := enc.Encode(adr); err != nil {
            return err
        }
    case "text":
        buf.WriteString(fmt.Sprintf("ADR %v: %v\n", adr["id"], adr["title"]))
        buf.WriteString(strings.Repeat("=", 60) + "\n")
        buf.WriteString(fmt.Sprintf("Status: %v\n", adr["status"]))
        buf.WriteString(fmt.Sprintf("Date:   %v\n\n", adr["date"]))
        if ctx, ok := adr["context"].(map[string]interface{}); ok {
            buf.WriteString("Context:\n")
            if v, ok := ctx["problem"].(string); ok {
                buf.WriteString("  Problem: " + v + "\n")
            }
            if v, ok := ctx["background"].(string); ok {
                buf.WriteString("  Background: " + v + "\n")
            }
        }
        if dec, ok := adr["decision"].(map[string]interface{}); ok {
            buf.WriteString("\nDecision:\n")
            if v, ok := dec["chosenOption"].(string); ok {
                buf.WriteString("  Chosen: " + v + "\n")
            }
            if v, ok := dec["rationale"].(string); ok {
                buf.WriteString("  Rationale: " + v + "\n")
            }
        }
    default: // markdown
        buf.WriteString(renderMarkdown(adr))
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

func renderMarkdown(adr map[string]interface{}) string {
    var b strings.Builder
    id := fmt.Sprintf("%v", adr["id"])
    title := fmt.Sprintf("%v", adr["title"])
    b.WriteString(fmt.Sprintf("# %s: %s\n\n", id, title))
    b.WriteString(fmt.Sprintf("- Status: %v\n", adr["status"]))
    b.WriteString(fmt.Sprintf("- Date: %v\n\n", adr["date"]))

    if ctx, ok := adr["context"].(map[string]interface{}); ok {
        b.WriteString("## Context\n\n")
        if v, ok := ctx["problem"].(string); ok && v != "" {
            b.WriteString("### Problem\n" + v + "\n\n")
        }
        if v, ok := ctx["background"].(string); ok && v != "" {
            b.WriteString("### Background\n" + v + "\n\n")
        }
        writeStringListSection(&b, ctx, "constraints", "Constraints")
        writeStringListSection(&b, ctx, "assumptions", "Assumptions")
    }

    if drivers, ok := adr["decisionDrivers"].([]interface{}); ok && len(drivers) > 0 {
        b.WriteString("## Decision Drivers\n\n")
        for _, d := range drivers {
            if m, ok := d.(map[string]interface{}); ok {
                driver := fmt.Sprintf("%v", m["driver"])
                weight := fmt.Sprintf("%v", m["weight"])
                rationale := fmt.Sprintf("%v", m["rationale"])
                line := fmt.Sprintf("- %s (weight %s)", driver, weight)
                if strings.TrimSpace(rationale) != "" {
                    line += ": " + rationale
                }
                b.WriteString(line + "\n")
            }
        }
        b.WriteString("\n")
    }

    if opts, ok := adr["consideredOptions"].([]interface{}); ok && len(opts) > 0 {
        b.WriteString("## Considered Options\n\n")
        for _, o := range opts {
            if m, ok := o.(map[string]interface{}); ok {
                name := fmt.Sprintf("%v", m["name"]) 
                desc := fmt.Sprintf("%v", m["description"]) 
                b.WriteString(fmt.Sprintf("### %s\n\n%s\n\n", name, desc))
                writeStringList(&b, m, "pros", "Pros")
                writeStringList(&b, m, "cons", "Cons")
            }
        }
    }

    if dec, ok := adr["decision"].(map[string]interface{}); ok {
        b.WriteString("## Decision\n\n")
        if v, ok := dec["chosenOption"].(string); ok && v != "" {
            b.WriteString("- Chosen Option: " + v + "\n")
        }
        if v, ok := dec["rationale"].(string); ok && v != "" {
            b.WriteString("- Rationale: " + v + "\n")
        }
        if v, ok := dec["implementation"].(string); ok && v != "" {
            b.WriteString("- Implementation: " + v + "\n")
        }
        b.WriteString("\n")
    }

    if cons, ok := adr["consequences"].(map[string]interface{}); ok {
        b.WriteString("## Consequences\n\n")
        writeStringList(&b, cons, "positive", "Positive")
        writeStringList(&b, cons, "negative", "Negative")
        writeStringList(&b, cons, "neutral", "Neutral")
    }

    if val, ok := adr["validation"].(map[string]interface{}); ok {
        if arr, ok := val["criteria"].([]interface{}); ok && len(arr) > 0 {
            b.WriteString("## Validation Criteria\n\n")
            for _, c := range arr {
                b.WriteString("- " + fmt.Sprintf("%v", c) + "\n")
            }
            b.WriteString("\n")
        }
        if mets, ok := val["metrics"].([]interface{}); ok && len(mets) > 0 {
            b.WriteString("## Metrics\n\n")
            for _, m := range mets {
                if mm, ok := m.(map[string]interface{}); ok {
                    parts := []string{}
                    if v, ok := mm["metric"].(string); ok && v != "" { parts = append(parts, v) }
                    if v, ok := mm["target"].(string); ok && v != "" { parts = append(parts, "target: "+v) }
                    if v, ok := mm["timeframe"].(string); ok && v != "" { parts = append(parts, "timeframe: "+v) }
                    if len(parts) > 0 { b.WriteString("- "+ strings.Join(parts, ", ") +"\n") }
                }
            }
            b.WriteString("\n")
        }
    }

    if links, ok := adr["links"].([]interface{}); ok && len(links) > 0 {
        b.WriteString("## Links\n\n")
        for _, l := range links {
            if m, ok := l.(map[string]interface{}); ok {
                title := fmt.Sprintf("%v", m["title"]) 
                url := fmt.Sprintf("%v", m["url"]) 
                typ := fmt.Sprintf("%v", m["type"]) 
                label := title
                if strings.TrimSpace(typ) != "" { label += " (" + typ + ")" }
                b.WriteString(fmt.Sprintf("- [%s](%s)\n", label, url))
            }
        }
        b.WriteString("\n")
    }

    if ai, ok := adr["aiMetadata"].(map[string]interface{}); ok {
        if tags, ok := ai["tags"].([]interface{}); ok && len(tags) > 0 {
            b.WriteString("## Tags\n\n")
            // stable order
            ts := make([]string, 0, len(tags))
            for _, t := range tags { ts = append(ts, fmt.Sprintf("%v", t)) }
            sort.Strings(ts)
            for _, t := range ts { b.WriteString("- " + t + "\n") }
            b.WriteString("\n")
        }
    }

    return b.String()
}

func writeStringListSection(b *strings.Builder, m map[string]interface{}, key, header string) {
    if arr, ok := m[key].([]interface{}); ok && len(arr) > 0 {
        b.WriteString("### " + header + "\n")
        for _, v := range arr {
            b.WriteString("- " + fmt.Sprintf("%v", v) + "\n")
        }
        b.WriteString("\n")
    }
}

func writeStringList(b *strings.Builder, m map[string]interface{}, key, header string) {
    if arr, ok := m[key].([]interface{}); ok && len(arr) > 0 {
        b.WriteString("**" + header + ":**\n")
        for _, v := range arr {
            b.WriteString("- " + fmt.Sprintf("%v", v) + "\n")
        }
        b.WriteString("\n")
    }
}
