package commands

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/chalet-do/chalet-cli/chalet"
	"github.com/chalet-do/chalet-cli/internal/browser"
	"github.com/chalet-do/chalet-cli/internal/config"
	"github.com/chalet-do/chalet-cli/mcpserver"
)

// A seam so tests can drive the server over memory instead of stdin/stdout.
var mcpTransport = func() mcp.Transport { return &mcp.StdioTransport{} }

// How the person you act for signs in again here, for the hint of an
// unauthorized answer: with a new token, or an agent with a new connection.
const (
	signIn      = "The token is wrong, revoked, or may only read. The person you act for can make a new one in Chalet's settings and run `chalet auth login`."
	agentSignIn = "The connection is disconnected, or the agent is removed. The person you act for can connect the agent again on its page in Chalet's settings, and run `chalet auth login --agent`."
)

func mcpCommand() *cobra.Command {
	var cfg mcpserver.Config
	var readOnly bool
	var folders []string

	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve Chalet to Claude Desktop and Claude Code over stdio",
		Long: "Run an MCP server on stdin/stdout, for Claude Code and Claude Desktop.\n\n" +
			"It reads and writes; --read-only serves the reading tools alone. A trash\n" +
			"or an archive only opens Chalet's confirm page in your browser: nothing\n" +
			"happens until you click there. It sends files only from the folders --files\n" +
			"names.\n\n" +
			"  claude mcp add --scope user chalet -- chalet mcp",
		Args: cobra.NoArgs,
		Annotations: map[string]string{
			"agent_notes": "Long-running server; stdout speaks the MCP wire protocol. Not for interactive use.",
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			// Logs go to stderr: stdout belongs to the MCP wire.
			logger := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), nil))

			_, client, err := client(cmd.Context())
			if err != nil {
				return err
			}
			if client.Folders, err = expanded(folders); err != nil {
				return err
			}
			cfg.Writes, cfg.SignIn = !readOnly, signIn
			if isAgent(client) {
				cfg.SignIn = agentSignIn
			}

			catalog, err := mcpserver.LoadCatalog(cmd.Context(), client)
			if err != nil {
				return err
			}

			// Without the name the server still serves; the tools answer
			// for themselves if the token no longer works.
			if cfg.Account, err = account(cmd.Context(), client); err != nil {
				logger.Warn("could not name the account", "error", err)
			}

			server, err := mcpserver.New(catalog, client, browser.Open, cfg, Version, logger)
			if err != nil {
				return err
			}
			if warning := config.KeychainWarning(); warning != "" {
				logger.Warn(warning)
			}
			logger.Info("serving Chalet over stdio", "url", client.BaseURL, "account", client.Account, "writes", cfg.Writes, "tools", server.Tools)
			return server.Run(cmd.Context(), mcpTransport())
		},
	}
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "serve only the tools that read")
	// The opt-in from when the server only read by default. Accepted and
	// ignored, so a config that still passes it keeps starting.
	cmd.Flags().Bool("writes", true, "")
	_ = cmd.Flags().MarkHidden("writes")
	cmd.Flags().StringSliceVar(&cfg.Domains, "domains", nil, "serve only these domains (comma-separated, e.g. my,todos)")
	cmd.Flags().StringSliceVar(&folders, "files", chalet.DefaultFolders(), "send files only from these folders (comma-separated)")
	return cmd
}

// expanded writes out a leading ~, which no shell does for a client's config.
func expanded(folders []string) ([]string, error) {
	whole := make([]string, len(folders))
	for i, folder := range folders {
		if rest, ok := strings.CutPrefix(folder, "~"); ok && (rest == "" || rest[0] == '/' || rest[0] == filepath.Separator) {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, err
			}
			folder = filepath.Join(home, rest)
		}
		if !filepath.IsAbs(folder) {
			return nil, fmt.Errorf("--files %s: give the folder's full path", folder)
		}
		whole[i] = folder
	}
	return whole, nil
}

// account is the profile's account, as the server names it to Claude: the
// identity answers with every account its token reaches.
func account(ctx context.Context, client *chalet.Client) (chalet.Account, error) {
	who, err := client.Identity(ctx)
	if err != nil {
		return chalet.Account{}, err
	}
	for _, a := range who.Accounts {
		if fmt.Sprint(a.ID) == client.Account {
			return a, nil
		}
	}
	return chalet.Account{}, fmt.Errorf("the token does not reach account %s", client.Account)
}
