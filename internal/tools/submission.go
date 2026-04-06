package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/anfeespi/codeforces-mcp/internal/client"
)

// RegisterSubmissionTools registers all submission-related MCP tools.
func RegisterSubmissionTools(s *server.MCPServer, cf *client.Client) {
	s.AddTool(
		mcp.NewTool("get_user_submissions",
			mcp.WithDescription("Returns the submissions of a specific user. Supports pagination."),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithString("handle", mcp.Required(), mcp.Description("Codeforces handle of the user.")),
			mcp.WithNumber("from", mcp.Description("1-based index of the first submission to return.")),
			mcp.WithNumber("count", mcp.Description("Number of submissions to return.")),
		),
		userSubmissionsHandler(cf),
	)

	s.AddTool(
		mcp.NewTool("get_recent_submissions",
			mcp.WithDescription("Returns recent submissions across the entire Codeforces platform."),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithNumber("max_count", mcp.Description("Maximum number of recent actions to return. Default is 30.")),
		),
		recentSubmissionsHandler(cf),
	)
}

func userSubmissionsHandler(cf *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := req.GetString("handle", "")
		if handle == "" {
			return mcp.NewToolResultError("handle is required"), nil
		}

		from := req.GetInt("from", 0)
		count := req.GetInt("count", 0)

		submissions, err := cf.UserStatus(handle, from, count)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return mcp.NewToolResultJSON(submissions)
	}
}

func recentSubmissionsHandler(cf *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		maxCount := req.GetInt("max_count", 30)

		actions, err := cf.RecentActions(maxCount)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return mcp.NewToolResultJSON(actions)
	}
}
