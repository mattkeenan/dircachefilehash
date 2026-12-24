package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff [left-ref] [right-ref]",
	Short: "Compare any two index references",
	Long: `Compare two index references and report the differences.

Forms:
  dcfh diff                       main against the filesystem (≡ dcfh status)
  dcfh diff <left>..<right>       a range of two keyword refs
  dcfh diff <left> <right>        any two refs, including paths

References use the same selector vocabulary as dcfhfind:
  main                 the canonical main.idx
  cache                the cache.idx
  cache+main           cache deltas applied over main (cache wins)
  fs-scan, filesystem  live filesystem scan; refreshes cache.idx as a side-effect
  snapshot:<x>         a snapshot, identified by exact id or by tag (latest match)
  <path>.idx           an arbitrary index file

A range is keyword-only: it must contain exactly one '..' and no '/'.
For a path, or a snapshot tag containing '/', use the two-argument form,
which is never split — so 'dcfh diff .. main' treats '..' as a path.

Filter flags, --print/--ignore scope markers, --no-ignore-file and
--interactive-tree work exactly as for status; see 'dcfh status --help'
for the grammar. Refs must precede the first --print/--ignore marker.

Files and directories that the filesystem scan cannot read are left out
of the report, with a warning for each; see 'dcfh status --help'.

Examples:
  dcfh diff main..filesystem                  # equivalent to dcfh status
  dcfh diff snapshot:monthly..main            # what's changed since the monthly snapshot
  dcfh diff snapshot:monthly fs-scan          # changes vs current filesystem
  dcfh diff snapshot:<id-a> snapshot:<id-b>   # difference between two snapshots
  dcfh diff main ../backup/main.idx --name '*.go'`,
	// DisableFlagParsing: cobra would treat filter flags and markers as
	// positionals. resolveScopes parses argv instead.
	Args:               cobra.ArbitraryArgs,
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		state, prints, ignores, positionals, noIgnoreFile, err := resolveScopes(args, cmdDiff)
		if err != nil {
			return err
		}
		left, right, err := parseRefArgs(positionals)
		if err != nil {
			return err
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

		return runDiffLike(ctx, diffLikeRequest{
			left:         left,
			right:        right,
			prints:       prints,
			ignores:      ignores,
			noIgnoreFile: noIgnoreFile,
			treeWanted:   state.interactiveTree,
			envelope:     envelopeDiff,
			repoRoot:     repoRoot,
			metaDir:      metaDir,
		})
	},
}

func init() {
	registerHelpFlags(diffCmd.Flags(), cmdDiff)
	rootCmd.AddCommand(diffCmd)
}
