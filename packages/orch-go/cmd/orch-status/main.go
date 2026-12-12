package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdout))
}

func run(args []string, getenv func(string) string, stdout io.Writer) int {
	flags := flag.NewFlagSet("orch-status", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	timeout := flags.Duration("timeout", 5*time.Second, "daemon request timeout")
	if err := flags.Parse(args); err != nil {
		fmt.Fprintf(stdout, "orch-status: %v\n", err)
		return 1
	}

	dir, err := daemon.Dir(getenv)
	if err != nil {
		fmt.Fprintf(stdout, "orch-status: %v\n", err)
		return 1
	}
	client, err := daemon.Client(dir, *timeout)
	if err != nil {
		fmt.Fprintf(stdout, "orch-status: %v\n", err)
		return 1
	}
	response, err := client.DaemonStatusWithResponse(context.Background())
	if err != nil {
		fmt.Fprintf(stdout, "orch-status: %v\n", err)
		return 1
	}
	if response.JSON200 != nil {
		encoded, err := json.MarshalIndent(response.JSON200, "", "  ")
		if err != nil {
			fmt.Fprintf(stdout, "orch-status: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, string(encoded))
		return 0
	}
	var rpcError orchd.RPCError
	if err := json.Unmarshal(response.Body, &rpcError); err == nil && rpcError.Code != "" {
		fmt.Fprintf(stdout, "orch-status: %s: %s\n", rpcError.Code, rpcError.Message)
	} else {
		fmt.Fprintf(stdout, "orch-status: orchd answered %s\n", response.HTTPResponse.Status)
	}
	return 1
}
