package main

import (
	"fmt"
	"os"

	"github.com/mattbarlow-sg/spec-maker/cmd/mpc"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: spec-maker <command> [arguments]")
		fmt.Println("\nAvailable commands:")
		fmt.Println("  mpc     MPC (Model Predictive Control) validation and management")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "mpc":
		// Directly run the mpc command
		if err := mpc.Execute(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}