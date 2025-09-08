package main

import (
    "fmt"
    "os"

    "github.com/mattbarlow-sg/spec-maker/cmd/adr"
    "github.com/mattbarlow-sg/spec-maker/cmd/bpmn"
    "github.com/mattbarlow-sg/spec-maker/cmd/facets"
    "github.com/mattbarlow-sg/spec-maker/cmd/mpc"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: spec-maker <command> [arguments]")
        fmt.Println("\nAvailable commands:")
        fmt.Println("  adr     ADR (Architecture Decision Records) validation and rendering")
        fmt.Println("  bpmn    BPMN process validation and rendering")
        fmt.Println("  mpc     MPC (Model Predictive Control) validation and management")
        fmt.Println("  facets  Facets catalog validation, rendering, and generation")
        os.Exit(1)
    }

	switch os.Args[1] {
    case "adr":
        // Run the adr command
        if err := adr.Execute(os.Args[2:]); err != nil {
            fmt.Fprintln(os.Stderr, err)
            os.Exit(1)
        }
    case "bpmn":
        // Run the bpmn command
        if err := bpmn.Execute(os.Args[2:]); err != nil {
            fmt.Fprintln(os.Stderr, err)
            os.Exit(1)
        }
    case "mpc":
        // Directly run the mpc command
        if err := mpc.Execute(os.Args[2:]); err != nil {
            fmt.Fprintln(os.Stderr, err)
            os.Exit(1)
		}
    case "facets":
        // Run the facets command
        if err := facets.Execute(os.Args[2:]); err != nil {
            fmt.Fprintln(os.Stderr, err)
            os.Exit(1)
        }
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
