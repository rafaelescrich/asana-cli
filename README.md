# asana-cli

A Go CLI for the [Asana API](https://developers.asana.com).

## Setup

1. **Personal access token**  
   Create a token in Asana: [Apps → Developer console → Personal access tokens](https://app.asana.com/0/my-apps).

2. **Environment**  
   Put your token in a `.env` file in the project root (no quotes, no spaces around `=`):
   ```bash
   ASANA_ACCESS_TOKEN=0/your_token_here
   ```
   Or set `ASANA_ACCESS_TOKEN` or `ASANA_TOKEN` in your shell, or use `--token` / `-t` on any command.

## Build

```bash
go build -o asana .
```

## Install (add to PATH)

**System-wide** (requires write access to `/usr/local/bin`):

```bash
make install
# or with sudo if needed:
sudo make install
```

**User-only** (no sudo; add `~/.local/bin` to PATH if needed):

```bash
PREFIX=$(HOME)/.local make install
```

Then ensure the install directory is on your PATH. For example in `~/.zshrc`:

```bash
export PATH="$HOME/.local/bin:$PATH"   # if you used PREFIX=$HOME/.local
# /usr/local/bin is usually already on PATH on macOS
```

Uninstall: `make uninstall` (or `PREFIX=$HOME/.local make uninstall`).

## Test

```bash
go test ./...
```

Unit tests cover the HTTP client (with a mock server), MCP tool logic (with a fake API), and the root command (subcommands and help).

## Lint and security

Run formatting, security (gosec), and lint (golint) checks, then tests:

```bash
make check
```

- **`make fmt-check`** – fail if code is not formatted (CI)
- **`make fmt`** – format code with `gofmt -s -w`
- **`make gosec`** – run [gosec](https://github.com/securego/gosec) for security issues
- **`make lint`** – run [golint](https://pkg.go.dev/golang.org/x/lint/golint)
- **`make check`** – all of the above plus `go test ./...`

## Commands

| Command | Description |
|--------|-------------|
| `asana whoami` | Show the current authenticated user |
| `asana workspaces` | List workspaces visible to you |
| `asana tasks` | List or get tasks (see below) |
| `asana mcp` | Run the MCP server for Cursor (see below) |

### Tasks

- **Get a single task:**  
  `asana tasks <task_gid>`

- **List tasks in a project:**  
  `asana tasks --project <project_gid>`

- **List your tasks in a workspace:**  
  `asana tasks --workspace <workspace_gid>`

Use `asana workspaces` to get workspace GIDs and the Asana UI or API to get project GIDs.

## MCP (Cursor)

The CLI can run as a [Model Context Protocol](https://modelcontextprotocol.io) server so Cursor (or another MCP client) can call Asana tools: **asana_whoami**, **asana_workspaces**, **asana_tasks_list**, **asana_task_get**.

### Add to Cursor

1. **Build the CLI** (if you haven’t): `go build -o asana .`
2. **Configure MCP** in Cursor:
   - **Cursor Settings** → **Features** → **MCP** → **Add new MCP server**
   - Or edit the config file directly:
     - **Project-only:** `.cursor/mcp.json` in this repo
     - **All projects:** `~/.cursor/mcp.json`
3. **Use stdio** with the full path to the binary and `mcp` as the only argument. Example for **project-level** (`.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "asana": {
      "command": "/absolute/path/to/asana-cli/asana",
      "args": ["mcp"],
      "env": {
        "ASANA_ACCESS_TOKEN": "0/your_token_here"
      }
    }
  }
}
```

You can omit `env` if the token is set in your shell or in a `.env` in the same directory as the binary. Use `command` as the path to your built `asana` binary (e.g. `"/Users/you/Projects/OpenAssets/asana-cli/asana"`). See `.cursor/mcp.json.example` for a copy-paste template.

4. **Restart Cursor** so it picks up the new server. The Asana tools will then be available to the composer/agent.

## API spec

This project uses the official [Asana OpenAPI spec](https://raw.githubusercontent.com/Asana/openapi/master/defs/asana_oas.yaml); see `openapi.yml` in this repo.
