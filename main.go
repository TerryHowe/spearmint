package main

import (
	"fmt"
	"os"
	"strings"

	"oras.land/oras/cmd/oras/root"
)

func main() {
	// Push 1.0/artifact.txt to docker.io/terrylhowe/artifact:1.0
	args := []string{"push", "docker.io/terrylhowe/artifact:1.0", "1.0/artifact.txt", "--debug"}
	cmd := root.New()
	cmd.SetArgs(args)
	builder := &strings.Builder{}
	cmd.SetOut(builder)
	fmt.Printf("Executing 'oras %s':\n", strings.Join(args, " "))
	err := cmd.Execute()
	fmt.Println(builder.String())
	if err != nil {
		fmt.Printf("Failed to execute: %v\n", err)
		os.Exit(1)
	}

	// Push 1.1/artifact.txt to docker.io/terrylhowe/artifact:1.1
	args = []string{"push", "docker.io/terrylhowe/artifact:1.1", "1.1/artifact.txt", "--debug"}
	cmd = root.New()
	cmd.SetArgs(args)
	builder = &strings.Builder{}
	cmd.SetOut(builder)
	fmt.Printf("Executing 'oras %s':\n", strings.Join(args, " "))
	err = cmd.Execute()
	fmt.Println(builder.String())
	if err != nil {
		fmt.Printf("Failed to execute: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}
