// Command ottam-check does the operation check of the core (SPEC.md, section 5) on three files: a
// declaration, its vazhi graph file and its vazhi table file.
//
// It writes the result as one JSON object to the standard output. The exit code is 0 for the status
// ok, 1 for a refusal and 2 for a fault of the command line or of a file read.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/mohanraj00/ottam/core"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, out, problems io.Writer) int {
	if len(args) != 3 {
		fmt.Fprintln(problems, "usage: ottam-check <declaration file> <graph file> <table file>")
		return 2
	}
	var inputs [3][]byte
	for i, path := range args {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(problems, "ottam-check:", err)
			return 2
		}
		inputs[i] = data
	}
	result := core.Check(inputs[0], inputs[1], inputs[2])
	if _, err := out.Write(append(result.JSON(), '\n')); err != nil {
		fmt.Fprintln(problems, "ottam-check:", err)
		return 2
	}
	if result.Status != "ok" {
		return 1
	}
	return 0
}
