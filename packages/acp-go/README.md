# ACP Go

`acp` is a standard-library Go client implementation of the Agent Client Protocol (ACP), the JSON-RPC protocol used by an agent and its client. It targets protocol version 1 and the stable schema pinned at 1.31.0.

The intended client flow is to start an ACP agent, initialize the connection, create a session, then send a prompt:

```go
package main

import (
	"context"
	"log"

	"github.com/BryanCE/orch/packages/acp-go"
)

func main() {
	ctx := context.Background()
	agent, err := acp.StartAgent(ctx, "my-agent", nil)
	if err != nil {
		log.Fatal(err)
	}
	defer agent.Close()

	client := agent.Client()
	_, err = client.Initialize(ctx, acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersion})
	if err != nil {
		log.Fatal(err)
	}
	session, err := client.NewSession(ctx, acp.NewSessionRequest{Cwd: ".", McpServers: []acp.McpServer{}})
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.Prompt(ctx, acp.PromptRequest{SessionId: session.SessionId, Prompt: []acp.ContentBlock{acp.TextBlock{Text: "Hello"}}})
	if err != nil {
		log.Fatal(err)
	}
}
```

The client-side protocol surface is being implemented in stages. It does not yet cover unstable ACP methods, server-side agents, or schema versions newer than 1.31.0.
