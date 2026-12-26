package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
)

var (
	// Global flag variables bound to rootCmd persistent flags
	flagOutput           string
	flagJSON             bool
	flagVerbose          int
	flagDebug            string
	flagFilehash         string
	flagSymlinks         string
	flagSymlinksShortAll bool
	flagHashWorkers      int
	flagIndexLockTimeout int
	flagDryRun           bool
	flagGlobalMetaDir    string

	// Cached repo discovery — populated by PersistentPreRunE, reused by commands
	cachedRepoRoot string
	cachedMetaDir  string
)

// dryRunCommands take --dry-run. All others refuse it, a new one included: a
// command that ignored the option would change files in what looks like a trial.
var dryRunCommands = []string{cmdDupes, "snapshot forget", "snapshot remove", cmdUpdate}

// registerRootPersistentFlags installs the root persistent flag
// dialect on pf, binding each flag to its package-level global. Used
// by rootCmd.PersistentFlags() at init time and by the segment-zero
// parser inside the scope-marker preamble (which sets
// DisableFlagParsing=true and so must re-parse persistent flags
// itself).
func registerRootPersistentFlags(pf *pflag.FlagSet) {
	registerRootPersistentFlagsBound(pf, &rootPersistentTargets{
		Output:           &flagOutput,
		JSON:             &flagJSON,
		Verbose:          &flagVerbose,
		Debug:            &flagDebug,
		Filehash:         &flagFilehash,
		Symlinks:         &flagSymlinks,
		SymlinksShortAll: &flagSymlinksShortAll,
		HashWorkers:      &flagHashWorkers,
		IndexLockTimeout: &flagIndexLockTimeout,
		DryRun:           &flagDryRun,
		GlobalMetaDir:    &flagGlobalMetaDir,
	})
}

// rootPersistentTargets points at the variables every persistent
// flag should bind to. Pulled out so tail-segment parsers can pass
// throwaway locals instead of the package globals (see
// registerTailSegmentFlags).
type rootPersistentTargets struct {
	Output           *string
	JSON             *bool
	Verbose          *int
	Debug            *string
	Filehash         *string
	Symlinks         *string
	SymlinksShortAll *bool
	HashWorkers      *int
	IndexLockTimeout *int
	DryRun           *bool
	GlobalMetaDir    *string
}

func registerRootPersistentFlagsBound(pf *pflag.FlagSet, t *rootPersistentTargets) {
	pf.StringVarP(t.Output, "output", "o", "human", "output format: human, json, fdupes")
	pf.BoolVarP(t.JSON, "json", "j", false, "output in JSON format (alias for --output=json)")
	pf.CountVarP(t.Verbose, "verbose", "v", "verbose level (repeat for more: -v, -vv, -vvv)")
	pf.StringVarP(t.Debug, "debug", "D", "", "debug options (comma-separated)")
	pf.StringVarP(t.Filehash, "filehash", "f", "", "hash algorithm overrides (format: default:sha256)")
	pf.StringVar(t.Symlinks, "symlinks", "none", "symlink handling: all, internal, external, none")
	pf.BoolVarP(t.SymlinksShortAll, "follow-symlinks", "s", false, "follow symlinked directories (alias for --symlinks=all)")
	pf.IntVarP(t.HashWorkers, "hash-workers", "w", 0, "number of concurrent hash workers (0=use config default)")
	pf.IntVar(t.IndexLockTimeout, "index-lock-timeout", 0, "timeout in seconds for index memory locks (0=use config default)")
	pf.BoolVar(t.DryRun, "dry-run", false, "show what would be done without actually doing it (only with: "+strings.Join(dryRunCommands, ", ")+")")
	pf.StringVar(t.GlobalMetaDir, "meta-dir", "", "path to an external .dcfh directory (overrides auto-discovery)")
}

// registerThrowawayRootPersistentFlags binds the persistent dialect
// to fresh locals on pf. Tail-segment parsers (--print / --ignore
// segments after segment zero) use this so a persistent flag is
// accepted syntactically without clobbering the value segment zero
// already wrote into the package globals.
func registerThrowawayRootPersistentFlags(pf *pflag.FlagSet) {
	registerRootPersistentFlagsBound(pf, &rootPersistentTargets{
		Output: new(string), JSON: new(bool), Verbose: new(int),
		Debug: new(string), Filehash: new(string), Symlinks: new(string),
		SymlinksShortAll: new(bool), HashWorkers: new(int),
		IndexLockTimeout: new(int), DryRun: new(bool), GlobalMetaDir: new(string),
	})
}

var rootCmd = &cobra.Command{
	Use:   "dcfh",
	Short: "Directory Cache File Hash",
	Long:  "A fast file indexing, hashing, and duplicate detection tool",
	// Silence cobra's default usage and error printing — we handle it ourselves
	SilenceUsage:  true,
	SilenceErrors: true,
	Version:       getVersionString(),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Scope-marker commands parse argv inside RunE; finalise there.
		if cmd.DisableFlagParsing {
			return nil
		}
		return finaliseRootFlags(cmd)
	},
}

// finaliseRootFlags refuses --dry-run where it does not work, then
// applies post-parse normalisation: --json/-s aliasing, output-format
// validation, debug/verbose plumbing, --meta-dir resolution, and
// viper-driven config defaults. Expects every root persistent flag
// global to already hold its parsed value.
func finaliseRootFlags(cmd *cobra.Command) error {
	// First, so that a refusal touches no repository.
	path := cmd.CommandPath()
	name := strings.TrimPrefix(path, cmd.Root().Name()+" ")
	if flagDryRun && name != "help" && !slices.Contains(dryRunCommands, name) {
		return fmt.Errorf("--dry-run does not work with '%s', only with: %s", path, strings.Join(dryRunCommands, ", "))
	}

	if flagJSON && flagOutput != "human" {
		return fmt.Errorf("cannot use both --json and --output flags together")
	}
	if flagJSON {
		flagOutput = "json"
	}
	if flagSymlinksShortAll {
		flagSymlinks = "all"
	}
	switch flagOutput {
	case "human", "json", "fdupes":
	default:
		return fmt.Errorf("invalid output format '%s'. Supported formats: human, json, fdupes", flagOutput)
	}

	dcfh.InitDebugFlags(flagDebug)
	if flagDebug != "" {
		dcfh.LogDebugFlags()
	}
	if flagVerbose > 0 {
		dcfh.SetVerboseLevel(flagVerbose)
	}

	if flagGlobalMetaDir != "" && cmd.Name() != "init" {
		uri, err := dcfh.ParseRepoURI(flagGlobalMetaDir)
		if err != nil {
			return fmt.Errorf("failed to parse --meta-dir: %w", err)
		}
		if uri.Scheme != "file" {
			return fmt.Errorf("%w: --meta-dir=%s; put remote URIs in [repository] root instead", dcfh.ErrRemoteNotImplemented, flagGlobalMetaDir)
		}
		rootDir, metaDir, err := dcfh.ResolveRepository(uri.Path)
		if err != nil {
			return fmt.Errorf("failed to resolve --meta-dir: %w", err)
		}
		cachedRepoRoot = rootDir
		cachedMetaDir = metaDir
	}

	applyViperDefaults(cmd)
	return nil
}

func init() {
	registerRootPersistentFlags(rootCmd.PersistentFlags())

	// Register completion functions for flag values
	_ = rootCmd.RegisterFlagCompletionFunc("output", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"human", "json", "fdupes"}, cobra.ShellCompDirectiveNoFileComp
	})
	_ = rootCmd.RegisterFlagCompletionFunc("symlinks", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"all", "internal", "external", "none"}, cobra.ShellCompDirectiveNoFileComp
	})

	// Set version template to match existing format
	rootCmd.SetVersionTemplate("{{.Version}}\n")
}

// applyViperDefaults loads .dcfh/config via viper and applies defaults
// for any flags that were not explicitly set on the command line.
func applyViperDefaults(cmd *cobra.Command) {
	// Find the .dcfh directory
	_, metaDir, err := findDcfhRepo()
	if err != nil {
		// No repo found — skip config loading (e.g. running init or completion)
		return
	}

	configPath := filepath.Join(metaDir, "config")
	viper.SetConfigFile(configPath)
	viper.SetConfigType("ini")

	if err := viper.ReadInConfig(); err != nil {
		// Config file not found is fine (might not exist yet)
		return
	}

	// Apply config defaults only for flags not explicitly set by user
	if !cmd.Flags().Changed("hash-workers") {
		if v := viper.GetInt("performance.hash_workers"); v > 0 {
			flagHashWorkers = v
		}
	}
	if !cmd.Flags().Changed("index-lock-timeout") {
		if v := viper.GetInt("performance.index_lock_timeout"); v > 0 {
			flagIndexLockTimeout = v
		}
	}
	if !cmd.Flags().Changed("output") && !cmd.Flags().Changed("json") {
		if v := viper.GetString("output.format"); v != "" {
			flagOutput = v
		}
	}
}

// handleSignals implements two-stage interrupt handling: the first signal
// cancels the context (graceful shutdown) and prints a notice; a second signal
// force-exits with status 130 (128 + SIGINT). Factored as a pure function over
// injected seams (notify, exit) so the two-stage logic is unit-testable without
// real signals or a real process exit.
//
// The two-stage behaviour applies to any registered signal (SIGINT/SIGTERM/
// SIGPIPE) in any order: the first of any cancels, the second of any
// force-exits. This preserves the existing three-signal set; a benign SIGPIPE
// could in principle consume the first slot, but Go's runtime already
// special-cases SIGPIPE on background FDs, so that is rare in practice.
func handleSignals(sigCh <-chan os.Signal, cancel context.CancelFunc, notify func(), exit func(int)) {
	<-sigCh
	notify()
	cancel()
	<-sigCh
	exit(130) // 128 + SIGINT
}

// setupSignalContext creates a context that is cancelled on the first SIGINT,
// SIGTERM, or SIGPIPE; a second such signal force-exits the process. Used in
// main() to wire signal handling into cobra's context. The returned cancel is
// safe to call from the deferred caller as well as the signal goroutine
// (context.CancelFunc is idempotent).
func setupSignalContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan os.Signal, 2) // buffered >=2 so a fast second ^C isn't dropped
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGPIPE)
	go handleSignals(ch, cancel,
		func() { fmt.Fprintln(os.Stderr, "interrupting… press Ctrl-C again to force-quit") },
		os.Exit)
	return ctx, cancel
}
