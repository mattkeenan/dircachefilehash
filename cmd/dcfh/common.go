package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"golang.org/x/term"

	"github.com/mattkeenan/dircachefilehash/cmd/dcfh/internal/tui"
	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
	"github.com/mattkeenan/dircachefilehash/pkg/fsdedupe"
)

// interactiveStatsMinWidth is the terminal width (columns) at or above
// which the viewer shows the right-hand before/after stats pane.
const interactiveStatsMinWidth = 80

// interactiveTreeWanted reports whether the post-run viewer should run:
// the flag is set AND stdout is an interactive TTY AND output is not
// JSON. This single predicate also gates update's change-set collection,
// so we never do the extra work when the viewer can't appear (FR3/AC1c).
func interactiveTreeWanted(flag bool) bool {
	// G115: os.Stdout.Fd() is the process's own stdout descriptor (a
	// small constant, 1), so the documented uintptr→int narrowing the
	// x/term API requires cannot overflow.
	return flag && getOutputFormat() != OutputJSON && term.IsTerminal(int(os.Stdout.Fd())) //nolint:gosec // G115: stdout fd is a small constant, no overflow
}

// launchInteractiveTree opens the read-only viewer when show is true. It
// is best-effort: a tree-build or screen-init failure is reported to
// stderr (sanitised) but never changes the command's exit status — the
// underlying status/update already completed and printed its summary
// (FR9). cs labels the tree's nodes; opts selects the tree source.
func launchInteractiveTree(ctx context.Context, repo dcfh.Repo, title string, cs dcfh.ChangeSet, show bool, opts ...dcfh.TreeOption) {
	if !show {
		return
	}
	tree, err := repo.PostRunTree(ctx, cs, opts...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "interactive tree: %s\n", dcfh.SanitiseLabel(err.Error()))
		return
	}
	if err := tui.Run(tree, tui.Options{Title: title, MinWidthForStats: interactiveStatsMinWidth}); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", dcfh.SanitiseLabel(err.Error()))
	}
}

// maxWarningLines is how many warnings printWarnings shows in full.
const maxWarningLines = 10

// printWarnings writes warnings to stderr, and only counts those after the
// first few. JSON output has them all, so nothing is written for it. Call it
// after the viewer has closed, which would cover the lines.
func printWarnings(stderr io.Writer, format OutputFormat, warnings []string) {
	if format == OutputJSON {
		return
	}
	shown := warnings[:min(len(warnings), maxWarningLines)]
	for _, w := range shown {
		_, _ = fmt.Fprintf(stderr, "Warning: %s\n", dcfh.SanitiseLabel(w))
	}
	if left := len(warnings) - len(shown); left > 0 {
		_, _ = fmt.Fprintf(stderr, "Warning: %d more; --json lists them all\n", left)
	}
}

// diffEnvelope selects the JSON shape runDiffLike emits.
type diffEnvelope int

const (
	envelopeDiff   diffEnvelope = iota // {left, right, modified, added, deleted, summary}
	envelopeStatus                     // StatusOutput
)

// diffLikeRequest carries everything status and diff share, so their
// byte-identity on the canonical pair is structural rather than kept in
// step by hand.
type diffLikeRequest struct {
	left, right  string
	prints       []dcfh.FilterOptions
	ignores      []dcfh.FilterOptions
	noIgnoreFile bool
	treeWanted   bool
	envelope     diffEnvelope
	repoRoot     string
	metaDir      string
}

// runDiffLike opens the repo, runs the diff, renders the report, then,
// best-effort, the interactive tree, and last the warnings. It owns the repo's lifetime so the
// tree always launches before repo.Close(): the TUI holds index-derived
// labels for its whole session, and inverting the order would fault after
// entering the alternate screen and leave the terminal raw.
//
// Argv-only invariant: left/right fall through to unconfined RefTypeFile
// opens. Safe because they originate in os.Args; audit any caller sourcing
// them from config, a request struct or the wire.
func runDiffLike(ctx context.Context, req diffLikeRequest) error {
	repo, err := dcfh.OpenRepo(ctx, req.metaDir)
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}
	defer func() { _ = repo.Close() }()

	result, err := repo.DiffRefs(ctx, dcfh.DiffRefsRequest{
		Options:      buildOptions(),
		Left:         req.left,
		Right:        req.right,
		Prints:       req.prints,
		Ignores:      req.ignores,
		NoIgnoreFile: req.noIgnoreFile,
	})
	if err != nil {
		return err
	}

	// DiffRefs is the single selector error surface; a parse failure here
	// just falls back to the generic renderer.
	leftRef, lerr := dcfh.ParseIndexRef(req.metaDir, req.left)
	rightRef, rerr := dcfh.ParseIndexRef(req.metaDir, req.right)
	canonical := lerr == nil && rerr == nil && leftRef.Type == dcfh.RefTypeMain && rightRef.Type == dcfh.RefTypeFsScan
	statusShape := req.envelope == envelopeStatus

	if statusShape || canonical {
		if err := renderStatusLike(ctx, repo, req, result, statusShape); err != nil {
			return err
		}
	} else if getOutputFormat() == OutputJSON {
		outputDiffJSON(displayLabel(req.left), displayLabel(req.right), result)
	} else {
		renderDiffHuman(os.Stdout, displayLabel(req.left), displayLabel(req.right), result)
	}

	cs := dcfh.ChangeSet{Added: result.Added, Modified: result.Modified, Deleted: result.Deleted}
	if statusShape {
		// status's tree is byte-identical to before: merged-index source,
		// tombstones supply deleted sizes.
		launchInteractiveTree(ctx, repo, "status", cs, interactiveTreeWanted(req.treeWanted))
		printWarnings(os.Stderr, getOutputFormat(), result.Warnings)
		return nil
	}
	var opts []dcfh.TreeOption
	if rerr == nil {
		opts = append(opts, dcfh.WithTreeRef(rightRef))
	}
	// The right ref has no entry for a deleted path, so its size rides the
	// ChangeSet. The title names both sides: with fs-scan on the left,
	// on-disk-only files show as Deleted.
	cs.DeletedSizes = result.DeletedSizes
	title := displayLabel(req.left) + " -> " + displayLabel(req.right)
	launchInteractiveTree(ctx, repo, title, cs, interactiveTreeWanted(req.treeWanted), opts...)
	printWarnings(os.Stderr, getOutputFormat(), result.Warnings)
	return nil
}

// renderStatusLike renders the canonical (main, fs-scan) pair in status's
// framing. statusJSON picks the StatusOutput envelope over the diff one.
func renderStatusLike(ctx context.Context, repo dcfh.Repo, req diffLikeRequest, result *dcfh.StatusResult, statusJSON bool) error {
	if getOutputFormat() == OutputJSON && !statusJSON {
		outputDiffJSON(displayLabel(req.left), displayLabel(req.right), result)
		return nil
	}
	relCwd, sinceStr, info, err := statusFraming(ctx, repo, req.repoRoot)
	if err != nil {
		return fmt.Errorf("failed to read repository info: %w", err)
	}
	if getOutputFormat() == OutputJSON {
		outputJSON(StatusOutput{
			Repository: req.repoRoot,
			WorkingDir: relCwd,
			Modified:   result.Modified,
			Added:      result.Added,
			Deleted:    result.Deleted,
			Summary: StatusSummary{
				ModifiedCount: len(result.Modified),
				AddedCount:    len(result.Added),
				DeletedCount:  len(result.Deleted),
				ModifiedBytes: result.ModifiedBytes,
				AddedBytes:    result.AddedBytes,
				DeletedBytes:  result.DeletedBytes,
				HasChanges:    result.HasChanges(),
				Since:         sinceStr,
			},
			IndexInfo: IndexInfo{FileCount: info.EntryCount},
			Warnings:  result.Warnings,
		})
		return nil
	}
	renderStatusHuman(os.Stdout, req.repoRoot, relCwd, sinceStr, result, info.EntryCount)
	return nil
}

// displayLabel is the user-facing spelling of a selector: alias-folded,
// then sanitised so a hostile path cannot reach the terminal raw.
func displayLabel(sel string) string {
	return dcfh.SanitiseLabel(dcfh.CanonicalName(sel))
}

// Output structures for JSON
type InitOutput struct {
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	Repository  string `json:"repository"`
	FileCount   int    `json:"file_count"`
	TotalSize   int64  `json:"total_size"`
	TimeElapsed string `json:"time_elapsed,omitempty"`
}

type StatusOutput struct {
	Repository string        `json:"repository"`
	WorkingDir string        `json:"working_dir,omitempty"`
	Modified   []string      `json:"modified"`
	Added      []string      `json:"added"`
	Deleted    []string      `json:"deleted"`
	Summary    StatusSummary `json:"summary"`
	IndexInfo  IndexInfo     `json:"index_info"`
	Warnings   []string      `json:"warnings,omitempty"`
}

type StatusSummary struct {
	ModifiedCount int    `json:"modified_count"`
	AddedCount    int    `json:"added_count"`
	DeletedCount  int    `json:"deleted_count"`
	ModifiedBytes int64  `json:"modified_bytes"`
	AddedBytes    int64  `json:"added_bytes"`
	DeletedBytes  int64  `json:"deleted_bytes"`
	HasChanges    bool   `json:"has_changes"`
	Since         string `json:"since,omitempty"`
}

type IndexInfo struct {
	FileCount int `json:"file_count"`
}

type UpdateOutput struct {
	Success      bool     `json:"success"`
	Message      string   `json:"message"`
	Repository   string   `json:"repository"`
	PathsUpdated []string `json:"paths_updated,omitempty"`
	FileCount    int      `json:"file_count"`
	TotalSize    int64    `json:"total_size"`
	TimeElapsed  string   `json:"time_elapsed"`
	Warnings     []string `json:"warnings,omitempty"`

	// Of a dry run only. omitzero keeps a list that is empty and not nil.
	DryRun   bool     `json:"dry_run,omitzero"`
	Added    []string `json:"added,omitzero"`
	Modified []string `json:"modified,omitzero"`
	Deleted  []string `json:"deleted,omitzero"`
}

type DuplicateInfo struct {
	SetCount  int `json:"set_count"`
	FileCount int `json:"file_count"`
}

type DupesOutput struct {
	Repository      string                `json:"repository"`
	DuplicateGroups []dcfh.DuplicateGroup `json:"duplicate_groups"`
	Summary         DuplicateSummary      `json:"summary"`
	DedupeResult    *fsdedupe.Result      `json:"dedupe_result,omitempty"`
}

type DuplicateSummary struct {
	GroupCount int `json:"group_count"`
	FileCount  int `json:"file_count"`
}

type ErrorOutput struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

// OutputFormat represents the supported output formats
type OutputFormat string

const (
	OutputHuman  OutputFormat = "human"
	OutputJSON   OutputFormat = "json"
	OutputFdupes OutputFormat = "fdupes"
)

// getOutputFormat returns the current output format from cobra flags.
// The PersistentPreRunE on rootCmd has already validated and resolved
// --json to --output=json, so we can just read flagOutput directly.
func getOutputFormat() OutputFormat {
	return OutputFormat(flagOutput)
}

// buildOptions builds a typed Options struct for Repo calls from cobra flag values.
func buildOptions() dcfh.Options {
	return dcfh.Options{
		Verbose:          flagVerbose,
		Filehash:         flagFilehash,
		Symlinks:         flagSymlinks,
		HashWorkers:      flagHashWorkers,
		IndexLockTimeout: flagIndexLockTimeout,
	}
}

// outputError outputs an error message in the appropriate format
func outputError(message string) {
	format := getOutputFormat()
	if format == OutputJSON {
		errorOut := ErrorOutput{
			Success: false,
			Error:   message,
		}
		if err := json.NewEncoder(os.Stderr).Encode(errorOut); err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
		}
	} else {
		fmt.Fprintf(os.Stderr, "Error: %s\n", message)
	}
}

// outputMessage outputs a message in the appropriate format
func outputMessage(message string) {
	format := getOutputFormat()
	if format == OutputJSON {
		successOut := struct {
			Success bool   `json:"success"`
			Message string `json:"message"`
		}{
			Success: true,
			Message: message,
		}
		if err := json.NewEncoder(os.Stdout).Encode(successOut); err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
		}
	} else {
		fmt.Println(message)
	}
}

// outputJSON outputs data as formatted JSON
func outputJSON(data any) { outputJSONTo(os.Stdout, os.Stderr, data) }

func outputJSONTo(stdout, stderr io.Writer, data any) {
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		_, _ = fmt.Fprintf(stderr, "Error encoding JSON: %v\n", err)
	}
}

// findDcfhRepo returns the (rootDir, metaDir) for the current repository.
// Results are cached after the first successful call.
//
// DisableFlagParsing commands must call it only after finaliseRootFlags:
// an earlier call returns the cwd discovery, and the caller's copy is
// not updated when --meta-dir later replaces the cache.
func findDcfhRepo() (string, string, error) {
	if cachedRepoRoot != "" {
		return cachedRepoRoot, cachedMetaDir, nil
	}

	rootDir, metaDir, err := dcfh.DiscoverRepository("")
	if err != nil {
		return "", "", err
	}

	cachedRepoRoot = rootDir
	cachedMetaDir = metaDir
	return rootDir, metaDir, nil
}

// pathsFromCwd turns path arguments that are relative to the current directory
// into ones relative to root, as the library reads them. It compares real paths,
// as either may be spelt through a symlink. Absolute and empty arguments are for
// the library to judge, and on a remote repository all of them are: the current
// directory means nothing there.
func pathsFromCwd(root string, args []string) ([]string, error) {
	if dcfh.IsRemote(root) {
		return args, nil
	}
	paths := slices.Clone(args)
	var realCwd, realRoot string
	for i, arg := range args {
		if arg == "" || filepath.IsAbs(arg) {
			continue
		}
		if realRoot == "" {
			cwd, err := os.Getwd()
			if err == nil {
				realCwd, err = filepath.EvalSymlinks(cwd)
			}
			if err != nil {
				return nil, fmt.Errorf("path %q: cannot find out the current directory: %w", arg, err)
			}
			if realRoot, err = filepath.EvalSymlinks(root); err != nil {
				return nil, fmt.Errorf("cannot read the root of the repository %q: %w", root, err)
			}
		}
		rel, err := filepath.Rel(realRoot, filepath.Join(realCwd, arg))
		if err != nil {
			return nil, err
		}
		paths[i] = rel
	}
	return paths, nil
}

// renderStatusHuman renders a StatusResult in the long-standing dcfh-status
// format, used whenever the parsed refs are (main, fs-scan). Entry paths
// are sanitised: they may come from an arbitrary index file.
func renderStatusHuman(w io.Writer, repoRoot, relCwd, sinceStr string, sr *dcfh.StatusResult, fileCount int) {
	fmt.Fprintf(w, "On branch main\n")
	if relCwd != "" {
		fmt.Fprintf(w, "Working directory: %s\n", relCwd)
	}
	fmt.Fprintf(w, "Repository root: %s\n", repoRoot)
	fmt.Fprintln(w)

	if !sr.HasChanges() {
		fmt.Fprintln(w, "Nothing to commit, working tree clean")
		if sinceStr != "" {
			fmt.Fprintf(w, "Index contains %d files since %s\n", fileCount, sinceStr)
		} else {
			fmt.Fprintf(w, "Index contains %d files\n", fileCount)
		}
		return
	}

	if len(sr.Modified) > 0 {
		fmt.Fprintln(w, "Changes not staged for commit:")
		fmt.Fprintln(w, "  (use \"dcfh update\" to update the index)")
		fmt.Fprintln(w)
		for _, path := range sr.Modified {
			fmt.Fprintf(w, "\tmodified:   %s\n", dcfh.SanitiseLabel(path))
		}
		fmt.Fprintln(w)
	}

	if len(sr.Added) > 0 {
		fmt.Fprintln(w, "Untracked files:")
		fmt.Fprintln(w, "  (use \"dcfh update\" to include in what will be committed)")
		fmt.Fprintln(w)
		for _, path := range sr.Added {
			fmt.Fprintf(w, "\t%s\n", dcfh.SanitiseLabel(path))
		}
		fmt.Fprintln(w)
	}

	if len(sr.Deleted) > 0 {
		fmt.Fprintln(w, "Changes not staged for commit:")
		fmt.Fprintln(w, "  (use \"dcfh update\" to update the index)")
		fmt.Fprintln(w)
		for _, path := range sr.Deleted {
			fmt.Fprintf(w, "\tdeleted:    %s\n", dcfh.SanitiseLabel(path))
		}
		fmt.Fprintln(w)
	}

	sinceSuffix := ""
	if sinceStr != "" {
		sinceSuffix = " since " + sinceStr
	}
	fmt.Fprintf(w, "Summary: %d modified (%s), %d added (%s), %d deleted (%s)%s\n",
		len(sr.Modified), formatFileSize(sr.ModifiedBytes),
		len(sr.Added), formatFileSize(sr.AddedBytes),
		len(sr.Deleted), formatFileSize(sr.DeletedBytes),
		sinceSuffix)
}

// renderDiffHuman renders a StatusResult as a generic two-sided diff, for
// any parsed pair other than (main, fs-scan). Labels arrive already
// sanitised (displayLabel); entry paths are sanitised here.
func renderDiffHuman(w io.Writer, leftLabel, rightLabel string, sr *dcfh.StatusResult) {
	fmt.Fprintf(w, "Diff: %s -> %s\n", leftLabel, rightLabel)
	fmt.Fprintln(w)

	if !sr.HasChanges() {
		fmt.Fprintln(w, "No differences.")
		return
	}

	if len(sr.Modified) > 0 {
		fmt.Fprintf(w, "Modified (%d, %s):\n", len(sr.Modified), formatFileSize(sr.ModifiedBytes))
		for _, path := range sr.Modified {
			fmt.Fprintf(w, "\tmodified:   %s\n", dcfh.SanitiseLabel(path))
		}
		fmt.Fprintln(w)
	}
	if len(sr.Added) > 0 {
		fmt.Fprintf(w, "Added on %s (%d, %s):\n", rightLabel, len(sr.Added), formatFileSize(sr.AddedBytes))
		for _, path := range sr.Added {
			fmt.Fprintf(w, "\tadded:      %s\n", dcfh.SanitiseLabel(path))
		}
		fmt.Fprintln(w)
	}
	if len(sr.Deleted) > 0 {
		fmt.Fprintf(w, "Missing on %s (%d, %s):\n", rightLabel, len(sr.Deleted), formatFileSize(sr.DeletedBytes))
		for _, path := range sr.Deleted {
			fmt.Fprintf(w, "\tdeleted:    %s\n", dcfh.SanitiseLabel(path))
		}
		fmt.Fprintln(w)
	}

	fmt.Fprintf(w, "Summary: %d modified (%s), %d added (%s), %d deleted (%s)\n",
		len(sr.Modified), formatFileSize(sr.ModifiedBytes),
		len(sr.Added), formatFileSize(sr.AddedBytes),
		len(sr.Deleted), formatFileSize(sr.DeletedBytes))
}

// outputDiffJSON emits the standard diff JSON envelope used by `dcfh diff`
// and `dcfh snapshot status`. Keeps the two paths from drifting on field
// names, ordering, or summary shape.
func outputDiffJSON(left, right string, sr *dcfh.StatusResult) {
	out := map[string]any{
		"left":     left,
		"right":    right,
		"modified": sr.Modified,
		"added":    sr.Added,
		"deleted":  sr.Deleted,
		"summary": StatusSummary{
			ModifiedCount: len(sr.Modified),
			AddedCount:    len(sr.Added),
			DeletedCount:  len(sr.Deleted),
			ModifiedBytes: sr.ModifiedBytes,
			AddedBytes:    sr.AddedBytes,
			DeletedBytes:  sr.DeletedBytes,
			HasChanges:    sr.HasChanges(),
		},
	}
	if len(sr.Warnings) > 0 {
		out["warnings"] = sr.Warnings
	}
	outputJSON(out)
}

// statusFraming derives the status-style framing values (working-dir relative
// to repo root, "since" timestamp from main.idx) for renderStatusLike.
func statusFraming(ctx context.Context, repo dcfh.Repo, repoRoot string) (relCwd, sinceStr string, info *dcfh.RepoInfo, err error) {
	cwd, _ := os.Getwd()
	relCwd, _ = filepath.Rel(repoRoot, cwd)
	if relCwd == "." {
		relCwd = ""
	}
	info, err = repo.Info(ctx)
	if err != nil {
		return "", "", nil, err
	}
	if !info.IndexTimestamp.IsZero() {
		sinceStr = info.IndexTimestamp.Format(time.RFC3339)
	} else if fi, statErr := os.Stat(info.IndexFile); statErr == nil {
		sinceStr = fi.ModTime().UTC().Format(time.RFC3339)
	}
	return relCwd, sinceStr, info, nil
}

// formatFileSize formats a file size in bytes to a human-readable string
func formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "kMGTPE"[exp])
}
