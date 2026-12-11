package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
)

func main() {
	os.Exit(run(os.Args[1:], map[string]string{protocol.OrchHomeEnv: os.Getenv(protocol.OrchHomeEnv)}, os.Stdout))
}

func run(args []string, env map[string]string, stdout io.Writer) int {
	flags := flag.NewFlagSet("orch-status", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	timeout := flags.Duration("timeout", 5*time.Second, "daemon request timeout")
	if err := flags.Parse(args); err != nil {
		fmt.Fprintf(stdout, "orch-status: %v\n", err)
		return 1
	}

	dir := env[protocol.OrchHomeEnv]
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(stdout, "orch-status: %v\n", err)
			return 1
		}
		dir = filepath.Join(home, protocol.OrchHomeDirectory)
	}

	c, err := client.New(dir, *timeout)
	if err != nil {
		fmt.Fprintf(stdout, "orch-status: %v\n", err)
		return 1
	}
	result, err := client.Do(context.Background(), c, protocol.CallDaemonStatus, protocol.NoParams{})
	if err != nil {
		var rpcError *protocol.RPCError
		if errors.As(err, &rpcError) {
			fmt.Fprintf(stdout, "orch-status: %s: %s\n", rpcError.Code, rpcError.Message)
		} else {
			fmt.Fprintf(stdout, "orch-status: %v\n", err)
		}
		return 1
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(stdout, "orch-status: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, string(encoded))
	return 0
}
