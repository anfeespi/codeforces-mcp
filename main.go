package main

import (
	"log"

	"github.com/mark3labs/mcp-go/server"

	"github.com/anfeespi/codeforces-mcp/internal/client"
	"github.com/anfeespi/codeforces-mcp/internal/tools"
)

func main() {
	s := server.NewMCPServer(
		"codeforces-mcp",
		"1.0.0",
		server.WithInstructions("Codeforces MCP Server provides tools to query the Codeforces competitive programming platform API. Use these tools to look up contests, user profiles, ratings, submissions, and standings."),
	)

	cf := client.New()

	tools.RegisterContestTools(s, cf)
	tools.RegisterUserTools(s, cf)
	tools.RegisterSubmissionTools(s, cf)

	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
}
