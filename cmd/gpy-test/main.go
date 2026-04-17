package main

import (
	"flag"
	"fmt"
	"os"
)

var Version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("gpy-test", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	versionFlag := fs.Bool("version", false, "print the version")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	if *versionFlag || (fs.NArg() == 1 && fs.Arg(0) == "version") {
		fmt.Fprintln(os.Stdout, Version)
		return 0
	}

	fmt.Fprintln(os.Stdout, "gpy-test says hello")
	return 0
}
