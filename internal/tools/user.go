package tools

import (
	"context"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/anfeespi/codeforces-mcp/internal/client"
)

// RegisterUserTools registers all user-related MCP tools.
func RegisterUserTools(s *server.MCPServer, cf *client.Client) {
	s.AddTool(
		mcp.NewTool("get_user_info",
			mcp.WithDescription("Returns information about one or more users, including rating, rank, and profile details."),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithString("handles", mcp.Required(), mcp.Description("Semicolon-separated list of Codeforces handles.")),
		),
		userInfoHandler(cf),
	)

	s.AddTool(
		mcp.NewTool("get_user_rating",
			mcp.WithDescription("Returns the complete rating history of a user, showing how their rating changed after each contest."),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithString("handle", mcp.Required(), mcp.Description("Codeforces handle of the user.")),
		),
		userRatingHandler(cf),
	)

	s.AddTool(
		mcp.NewTool("get_rated_users",
			mcp.WithDescription("Returns the list of all rated users on Codeforces. Warning: this can return a very large result."),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithBoolean("active_only", mcp.Description("If true, returns only users who were active in the last month. Default is true.")),
		),
		ratedUsersHandler(cf),
	)
}

func userInfoHandler(cf *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handlesStr := req.GetString("handles", "")
		if handlesStr == "" {
			return mcp.NewToolResultError("handles is required"), nil
		}

		handles := strings.Split(handlesStr, ";")
		users, err := cf.UserInfo(handles)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return mcp.NewToolResultJSON(users)
	}
}

func userRatingHandler(cf *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := req.GetString("handle", "")
		if handle == "" {
			return mcp.NewToolResultError("handle is required"), nil
		}

		changes, err := cf.UserRating(handle)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return mcp.NewToolResultJSON(changes)
	}
}

func ratedUsersHandler(cf *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		activeOnly := req.GetBool("active_only", true)

		users, err := cf.UserRatedList(activeOnly)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return mcp.NewToolResultJSON(users)
	}
}
