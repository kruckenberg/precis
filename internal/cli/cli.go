package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/kruckenberg/precis/internal/api"
	"github.com/kruckenberg/precis/internal/config"
	"github.com/kruckenberg/precis/internal/forge/localgit"
	"github.com/kruckenberg/precis/internal/issue"
	"github.com/kruckenberg/precis/internal/llm"
	"github.com/kruckenberg/precis/internal/llm/offline"
	"github.com/kruckenberg/precis/internal/review"
)

// Run is the CLI entrypoint.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 {
		usage(stderr)
		return 2
	}
	switch args[1] {
	case "review":
		if err := reviewCmd(args[2:], stdout, stderr); err != nil {
			_, _ = fmt.Fprintf(stderr, "precis review: %v\n", err)
			return 1
		}
		return 0
	case "-h", "--help", "help":
		usage(stdout)
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "unknown command: %q\n\n", args[1])
		usage(stderr)
		return 2
	}
}

func reviewCmd(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("review", flag.ContinueOnError)
	fs.SetOutput(stderr)
	port := fs.Int("port", 0, "loopback port (0 = ephemeral)")
	noOpen := fs.Bool("no-open", false, "do not open a browser")
	jsonOut := fs.Bool("json", false, "write the ReviewBrief JSON to stdout and exit")
	repoPath := fs.String("repo", "", "path to the git repository (default: current directory)")
	if err := fs.Parse(reorderFlags(args)); err != nil {
		return err
	}

	cfg := config.FromEnv()
	if *repoPath != "" {
		cfg.Repo = *repoPath
	}
	rangeSpec := ""
	if fs.NArg() > 0 {
		rangeSpec = fs.Arg(0)
	}

	svc, err := newService(cfg)
	if err != nil {
		return err
	}
	ctx := context.Background()
	brief, resolved, err := svc.Build(ctx, rangeSpec)
	if err != nil {
		return err
	}

	if *jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(brief)
	}

	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		return err
	}
	url := fmt.Sprintf("http://%s", ln.Addr().String())
	_, _ = fmt.Fprintf(stderr, "precis review %s\nserving %s\n", brief.Metadata.Range, url)

	srv := &http.Server{
		Handler:           api.New(svc, brief, resolved).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	if !*noOpen {
		if err := openBrowser(ctx, url); err != nil {
			_, _ = fmt.Fprintf(stderr, "could not open browser: %v\n", err)
		}
	}

	return <-errCh
}

func newService(cfg config.Config) (*review.Service, error) {
	if cfg.Forge != "localgit" {
		return nil, fmt.Errorf("forge %q is not implemented yet (localgit is available)", cfg.Forge)
	}
	repo, err := localgit.New(cfg.Repo)
	if err != nil {
		return nil, err
	}
	var tracker issue.Tracker = issue.Noop{}
	if cfg.Issues != "" && cfg.Issues != "noop" {
		return nil, fmt.Errorf("issue tracker %q is not implemented yet (noop is available)", cfg.Issues)
	}
	provider, err := newLLM(cfg.LLM)
	if err != nil {
		return nil, err
	}
	return &review.Service{Forge: repo, Issues: tracker, LLM: provider}, nil
}

func newLLM(cfg llm.Config) (llm.Provider, error) {
	switch cfg.Provider {
	case "", llm.ProviderOffline:
		return offline.New(), nil
	case llm.ProviderAnthropic, llm.ProviderOpenAI, llm.ProviderCLI:
		return nil, fmt.Errorf("llm provider %q is configured but not implemented yet; use offline", cfg.Provider)
	default:
		return nil, fmt.Errorf("unknown llm provider %q", cfg.Provider)
	}
}

func openBrowser(ctx context.Context, url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(ctx, "open", url)
	default:
		cmd = exec.CommandContext(ctx, "xdg-open", url)
	}
	return cmd.Start()
}

// reorderFlags lets `precis review HEAD~1..HEAD --json` work with the stdlib flag parser.
func reorderFlags(args []string) []string {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && i+1 < len(args) && needsValue(arg) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, arg)
	}
	return append(flags, positional...)
}

func needsValue(flagArg string) bool {
	name := strings.TrimLeft(flagArg, "-")
	switch name {
	case "port", "repo":
		return true
	default:
		return false
	}
}

func usage(w io.Writer) {
	_, _ = fmt.Fprintf(w, `precis — guided pull-request review

Usage:
  precis review [range] [--port N] [--no-open] [--json] [--repo PATH]

The default range is HEAD~1..HEAD. Examples:
  precis review
  precis review main..HEAD
  precis review HEAD~1..HEAD --json
`)
}

// Main is used by cmd/precis.
func Main() {
	os.Exit(Run(os.Args, os.Stdout, os.Stderr))
}
