package tools

import (
	"context"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/anfeespi/codeforces-mcp/internal/client"
)

// RegisterContestTools registers all contest-related MCP tools.
func RegisterContestTools(s *server.MCPServer, cf *client.Client) {
	s.AddTool(
		mcp.NewTool("get_contest_list",
			mcp.WithDescription("Returns a list of all past and upcoming Codeforces contests. Use gym=true to get gym contests instead."),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithBoolean("gym", mcp.Description("If true, returns gym contests. Default is false.")),
		),
		contestListHandler(cf),
	)

	s.AddTool(
		mcp.NewTool("get_contest_rating_changes",
			mcp.WithDescription("Returns the list of rating changes after a specific contest."),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithNumber("contest_id", mcp.Required(), mcp.Description("The ID of the contest.")),
		),
		contestRatingChangesHandler(cf),
	)

	s.AddTool(
		mcp.NewTool("get_contest_standings",
			mcp.WithDescription("Returns the standings (ranklist) of a contest. Can filter by specific handles."),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithNumber("contest_id", mcp.Required(), mcp.Description("The ID of the contest.")),
			mcp.WithNumber("from", mcp.Description("1-based index of the first row to return. Default is 1.")),
			mcp.WithNumber("count", mcp.Description("Number of rows to return.")),
			mcp.WithString("handles", mcp.Description("Semicolon-separated list of handles to filter by.")),
			mcp.WithBoolean("show_unofficial", mcp.Description("If true, includes unofficial participants.")),
		),
		contestStandingsHandler(cf),
	)

	s.AddTool(
		mcp.NewTool("get_contest_status",
			mcp.WithDescription("Returns submissions for a specific contest, optionally filtered by handle."),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithNumber("contest_id", mcp.Required(), mcp.Description("The ID of the contest.")),
			mcp.WithString("handle", mcp.Description("Codeforces handle to filter by.")),
			mcp.WithNumber("from", mcp.Description("1-based index of the first submission to return.")),
			mcp.WithNumber("count", mcp.Description("Number of submissions to return.")),
		),
		contestStatusHandler(cf),
	)
}

func contestListHandler(cf *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		gym := req.GetBool("gym", false)

		contests, err := cf.ContestList(gym)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return mcp.NewToolResultJSON(contests)
	}
}

func contestRatingChangesHandler(cf *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		contestID := req.GetInt("contest_id", 0)
		if contestID == 0 {
			return mcp.NewToolResultError("contest_id is required"), nil
		}

		changes, err := cf.ContestRatingChanges(contestID)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return mcp.NewToolResultJSON(changes)
	}
}

func contestStandingsHandler(cf *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		contestID := req.GetInt("contest_id", 0)
		if contestID == 0 {
			return mcp.NewToolResultError("contest_id is required"), nil
		}

		from := req.GetInt("from", 0)
		count := req.GetInt("count", 0)
		handlesStr := req.GetString("handles", "")
		showUnofficial := req.GetBool("show_unofficial", false)

		var handles []string
		if handlesStr != "" {
			handles = strings.Split(handlesStr, ";")
		}

		standings, err := cf.ContestStandings(contestID, from, count, handles, showUnofficial)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return mcp.NewToolResultJSON(standings)
	}
}

func contestStatusHandler(cf *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		contestID := req.GetInt("contest_id", 0)
		if contestID == 0 {
			return mcp.NewToolResultError("contest_id is required"), nil
		}

		handle := req.GetString("handle", "")
		from := req.GetInt("from", 0)
		count := req.GetInt("count", 0)

		submissions, err := cf.ContestStatus(contestID, handle, from, count)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return mcp.NewToolResultJSON(submissions)
	}
}
