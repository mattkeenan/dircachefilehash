package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the status of files in the repository",
	Long: `Show the status of files in the current dcfh repository.

Compares the current state of files with the last recorded state
in the index. Shows files that have been modified, added, or deleted
since the last update operation. Equivalent to 'dcfh diff' and
'dcfh diff main..filesystem' (byte-identical output).

Filter flags (--name, --min-size, --start-date, --end-date, --mtime,
--hash, …) narrow which changes are reported. Filters compose with
the scope-marker syntax: every filter flag belongs to a --print or
--ignore segment. Tokens before the first marker form an implicit
--print segment, so a bare flag list works like find(1):

  dcfh status --name '*.go'                        — print *.go changes
  dcfh status --print --name '*.go' --ignore --name '*_test.go'
                                                   — print .go but not test
  dcfh status --ignore --name '*.tmp'              — print everything except *.tmp
  dcfh status --no-ignore-file                     — bypass .dcfh/ignore

Across segments: --print groups AND together, --ignore groups OR
together (any matching ignore subtracts). An empty --print segment
(no filter flags between it and the next marker, or end of argv) is
the identity — it matches everything and constrains nothing.

--name / --iname / --path / --ipath patterns use gitignore syntax
(*, ?, [abc], **, leading '/' anchors to the repo root, trailing '/'
matches directories only, '!' negates) — the same dialect as a line
in .dcfh/ignore.

The scan refreshes the cache against on-disk truth regardless of
filters; --ignore is the one exception, since it can short-circuit
the scan walker.

What cannot be read, such as a file or directory of another user, is left
out of the report: status prints a warning for each such place, and the
exit code stays 0. The same goes for a file that disappears before it is
hashed. Name the place in .dcfh/ignore to silence it. If the
root of the repository cannot be read, status fails. The empty mount
point of a disk that is not mounted can be read, so the files of the disk
count as deleted.

--interactive-tree opens a gdu-style full-screen tree of the result
after the run, for ad-hoc browsing. It is TTY-only: ignored with
--json or when stdout is piped, and never modifies the index.`,
	// With DisableFlagParsing the cobra-level arg validator sees raw
	// flag tokens (--json, --print, …) as positionals and would reject
	// them. The RunE preamble enforces "no positional args" after
	// scope-marker parsing instead.
	Args:               cobra.ArbitraryArgs,
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		state, prints, ignores, positionals, noIgnoreFile, err := resolveScopes(args, cmdStatus)
		if err != nil {
			return err
		}
		// Must stay: forwarding positionals to parseRefArgs would turn
		// `dcfh status a.idx b.idx` into an unconfined two-ref diff.
		if len(positionals) > 0 {
			return fmt.Errorf("status accepts no positional arguments, got: %v", positionals)
		}
		if err := finaliseRootFlags(cmd); err != nil {
			return err
		}

		repoRoot, metaDir, err := findDcfhRepo()
		if err != nil {
			if getOutputFormat() == OutputHuman {
				fmt.Fprintf(os.Stderr, "Run 'dcfh init <dir>' to initialise a repository\n")
			}
			return err
		}

		// status ≡ diff main..filesystem; the shared route makes the
		// byte-identity structural.
		return runDiffLike(ctx, diffLikeRequest{
			left:         "main",
			right:        "fs-scan",
			prints:       prints,
			ignores:      ignores,
			noIgnoreFile: noIgnoreFile,
			treeWanted:   state.interactiveTree,
			envelope:     envelopeStatus,
			repoRoot:     repoRoot,
			metaDir:      metaDir,
		})
	},
}

func init() {
	registerHelpFlags(statusCmd.Flags(), cmdStatus)
	rootCmd.AddCommand(statusCmd)
}
