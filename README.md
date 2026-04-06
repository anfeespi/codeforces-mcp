# codeforces-mcp

A [Model Context Protocol (MCP)](https://modelcontextprotocol.io) server that provides tools to query the [Codeforces](https://codeforces.com) competitive programming platform API.

Built in Go using [mcp-go](https://github.com/mark3labs/mcp-go).

## Tools

| Tool | Description |
|------|-------------|
| `get_contest_list` | List all past and upcoming contests |
| `get_contest_rating_changes` | Rating changes after a specific contest |
| `get_contest_standings` | Contest standings with optional handle filtering |
| `get_contest_status` | Submissions for a contest |
| `get_user_info` | User profile details (rating, rank, etc.) |
| `get_user_rating` | Complete rating history of a user |
| `get_user_submissions` | Submissions by a specific user |
| `get_rated_users` | List of all rated users |
| `get_recent_submissions` | Recent submissions across the platform |

## Installation

### From source

```bash
go install github.com/anfeespi/codeforces-mcp@latest
```

### Build locally

```bash
git clone https://github.com/anfeespi/codeforces-mcp.git
cd codeforces-mcp
go build -o codeforces-mcp .
```

### Docker

```bash
docker build -t codeforces-mcp .
docker run -i --rm codeforces-mcp
```

## Usage with Claude Code

Add to your MCP settings:

```json
{
  "mcpServers": {
    "codeforces": {
      "command": "codeforces-mcp",
      "args": []
    }
  }
}
```

## Usage with Claude Desktop

Add to your `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "codeforces": {
      "command": "/path/to/codeforces-mcp",
      "args": []
    }
  }
}
```

## API Rate Limiting

The Codeforces API allows approximately 1 request per 2 seconds for unauthenticated access. This server enforces a 2-second delay between requests automatically.

## License

MIT
