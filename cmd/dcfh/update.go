package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
)

var updateCmd = &cobra.Command{
	Use:   "update [paths...]",
	Short: "Update the index with current file states",
	Long: `Update the index with current file states.

Scans the repository (or specified paths) and updates the index
with current file information including hashes, sizes, and timestamps.
This operation synchronises the index with the actual file system state.

Filter flags compose via the scope-marker syntax (see ` + "`dcfh status --help`" + `
for the full grammar and gitignore-pattern note). Only --ignore is
honoured at scan-time — it short-circuits the walker so subtracted
entries are never re-stat'd or re-hashed:

  dcfh update --ignore --name '*.tmp'              — skip *.tmp during scan
  dcfh update --no-ignore-file                     — bypass .dcfh/ignore

--print segments are accepted for symmetry with status/dupes but have
no effect on update.

Relative paths are read from the current directory. If the repository is
on an ssh server, they are read from the root of the remote tree. A path
that names nothing, on disk or in the main index, is an error, and then
nothing is updated. In a directory that was entered through a symlink,
relative paths name the files of the real directory: with --symlinks, name
a file below a followed symlink from outside it, as in link/file. With
paths, only files inside them are updated: all other
files keep their entries in the main index, whatever happened to them on
disk. Nothing else is scanned either, so changes elsewhere are found by
the next ` + "`dcfh status`" + `, which has to run before ` + "`dcfh dupes`" + `
knows of them.

An ignored file is dropped from the main index if it is inside the
paths, or if there are none. Once it is no longer ignored,
` + "`dcfh status`" + ` reports it as added.

What cannot be read, such as a file or directory of another user, keeps
its entries in the main index, and update prints a warning for each such
place; the exit code stays 0. A new file that cannot be read gets no
entry. The same goes for a file that disappears before it is hashed.
Name the place in .dcfh/ignore to drop its entries and the warning. If
the root of the repository cannot be read, update fails and changes
nothing. The empty mount point of a disk that is not mounted can be read,
so the files of the disk count as deleted.

With --dry-run, nothing in the meta dir is changed: update lists the files
whose entries it would add, modify or delete. It reads and hashes the
changed files like a real run, and stores no hash in the meta dir. To store
them, run ` + "`dcfh status`" + ` instead, which compares the whole repository.

--interactive-tree opens a gdu-style full-screen tree of the change
after the run, for ad-hoc browsing. It is TTY-only: ignored with
--json, with --dry-run or when stdout is piped. The viewer is read-only.

If the final rename onto main.idx fails, update prints a warning and
keeps the new index as a main-<timestamp>.idx file in the meta dir for
recovery (remove it by hand once recovered); the exit code stays 0.`,
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		state, prints, ignores, paths, noIgnoreFile, err := resolveScopes(args, cmdUpdate)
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

		fromRoot, err := pathsFromCwd(repoRoot, paths)
		if err != nil {
			return err
		}

		format := getOutputFormat()
		if format == OutputHuman {
			switch {
			case flagDryRun:
				fmt.Printf("DRY RUN: update in %s\n", dcfh.SanitiseLabel(repoRoot))
			case len(paths) > 0:
				fmt.Printf("Updating specified paths in %s\n", repoRoot)
			default:
				fmt.Printf("Updating entire repository in %s\n", repoRoot)
			}
			if flagVerbose > 0 {
				for _, path := range paths {
					fmt.Printf("  %s\n", dcfh.SanitiseLabel(path))
				}
			}
		}

		repo, err := dcfh.OpenRepo(ctx, metaDir)
		if err != nil {
			return fmt.Errorf("failed to open repository: %w", err)
		}
		defer func() { _ = repo.Close() }()

		if format == OutputHuman && flagVerbose > 0 {
			fmt.Println("Scanning directory...")
		}

		start := time.Now()

		// Only collect the op-classified change-set when the viewer will
		// actually run — avoids the extra bookkeeping on the piped/JSON
		// path and keeps it byte-for-byte unchanged.
		showTree := !flagDryRun && interactiveTreeWanted(state.interactiveTree)

		result, err := repo.Apply(ctx, dcfh.ApplyRequest{
			Options:        buildOptions(),
			Paths:          fromRoot,
			Prints:         prints,
			Ignores:        ignores,
			NoIgnoreFile:   noIgnoreFile,
			DryRun:         flagDryRun,
			CollectChanges: showTree,
		})
		if err != nil {
			return fmt.Errorf("failed to update index: %w", err)
		}

		if flagDryRun {
			renderDryRun(os.Stdout, os.Stderr, format, repoRoot, paths, result, time.Since(start))
		} else {
			renderUpdateResult(os.Stdout, os.Stderr, format, repoRoot, paths, result, time.Since(start))
		}

		// Post-run interactive tree (TTY-only). The change labels come
		// from the enriched UpdateResult (design KD3) — the pre-update
		// state is gone after the atomic rename, so this is the only
		// no-extra-walk source of update's change-set.
		launchInteractiveTree(ctx, repo, "update", dcfh.ChangeSet{
			Added:        result.Added,
			Modified:     result.Modified,
			Deleted:      result.Deleted,
			DeletedSizes: result.DeletedSizes,
		}, showTree)
		printWarnings(os.Stderr, format, result.Warnings)
		return nil
	},
}

// renderUpdateResult prints the outcome of an update, with its warnings only
// in JSON output. For the others see printWarnings.
func renderUpdateResult(stdout, stderr io.Writer, format OutputFormat, repoRoot string, paths []string, result *dcfh.UpdateResult, elapsed time.Duration) {
	if format == OutputJSON {
		message := "Successfully updated index"
		if len(result.Warnings) > 0 {
			message = "Updated with warnings"
		}
		outputJSONTo(stdout, stderr, updateOutput(message, repoRoot, paths, result, elapsed))
	} else {
		if len(paths) > 0 {
			_, _ = fmt.Fprintf(stdout, "Updated %d specified paths\n", len(paths))
		} else {
			_, _ = fmt.Fprintf(stdout, "Updated index\n")
		}
		if flagVerbose > 0 {
			_, _ = fmt.Fprintf(stdout, "✓ Completed in %v\n", elapsed.Round(time.Millisecond))
			_, _ = fmt.Fprintf(stdout, "✓ Indexed %d files, total size: %d bytes\n", result.FileCount, result.TotalSize)
		}
	}
}

// updateOutput is the JSON output that a real run and a dry run share.
func updateOutput(message, repoRoot string, paths []string, result *dcfh.UpdateResult, elapsed time.Duration) UpdateOutput {
	return UpdateOutput{
		Success:      true,
		Message:      message,
		Repository:   repoRoot,
		PathsUpdated: paths,
		FileCount:    result.FileCount,
		TotalSize:    result.TotalSize,
		TimeElapsed:  elapsed.Round(time.Millisecond).String(),
		Warnings:     result.Warnings,
	}
}

// renderDryRun is renderUpdateResult for a dry run.
func renderDryRun(stdout, stderr io.Writer, format OutputFormat, repoRoot string, paths []string, result *dcfh.UpdateResult, elapsed time.Duration) {
	if format == OutputJSON {
		// A list without a path is [], as in the output of status.
		list := func(paths []string) []string { return append([]string{}, paths...) }
		out := updateOutput("DRY RUN: main.idx was not changed", repoRoot, paths, result, elapsed)
		out.DryRun = true
		out.Added, out.Modified, out.Deleted = list(result.Added), list(result.Modified), list(result.Deleted)
		outputJSONTo(stdout, stderr, out)
		return
	}
	for _, change := range []struct {
		verb  string
		paths []string
	}{{"add", result.Added}, {"modify", result.Modified}, {"delete", result.Deleted}} {
		for _, path := range change.paths {
			_, _ = fmt.Fprintf(stdout, "Would %s entry: %s\n", change.verb, dcfh.SanitiseLabel(path))
		}
	}
	if len(result.Added)+len(result.Modified)+len(result.Deleted) == 0 {
		_, _ = fmt.Fprintln(stdout, "No entry in main.idx would change")
	} else {
		_, _ = fmt.Fprintf(stdout, "Would add %d, modify %d and delete %d entries; main.idx was not changed\n",
			len(result.Added), len(result.Modified), len(result.Deleted))
	}
	if flagVerbose > 0 {
		_, _ = fmt.Fprintf(stdout, "✓ Completed in %v\n", elapsed.Round(time.Millisecond))
		_, _ = fmt.Fprintf(stdout, "✓ Would index %d files, total size: %d bytes\n", result.FileCount, result.TotalSize)
	}
}

func init() {
	registerHelpFlags(updateCmd.Flags(), cmdUpdate)
	rootCmd.AddCommand(updateCmd)
}
