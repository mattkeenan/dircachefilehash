//go:build ignore

// rssprobe: throwaway task-33 harness for dcfh update RSS attribution.
//
// Every write, copy or RemoveAll goes through underWS/underAny first: the
// only tree this tool may change is ws. The read-only test bed (~matt/.dcfh)
// is only ever read (guard) or copied from by hand (d-plan Step 8).
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	ws           = "/var/tmp/dcfh-t33"
	dcfhBin      = "/usr/bin/dcfh"
	wantVersion  = "v0.13.32-LOCAL-ea18ad68"
	testbedRoot  = "~"
	testbedMeta  = "~/.dcfh"
	refIndexSize = 569634256 // test-bed main.idx at task start
	pprofAddr    = "localhost:6060"
	pprofPort    = 6060

	// pkg/format: unsafe.Sizeof(Entry{}) and HeaderSize (checksum lives in the header).
	entryBase  = 144
	headerSize = 104
)

var nameRe = regexp.MustCompile(`^[a-z0-9-]+$`)

func main() {
	if len(os.Args) < 2 {
		die("usage: rssprobe selfcheck|pathhist|gen|mutate|metasave|metarestore|run|summarise|guard")
	}
	cmds := map[string]func([]string) error{
		"selfcheck":   cmdSelfcheck,
		"pathhist":    cmdPathhist,
		"gen":         cmdGen,
		"mutate":      cmdMutate,
		"metasave":    cmdMetasave,
		"metarestore": cmdMetarestore,
		"run":         cmdRun,
		"summarise":   cmdSummarise,
		"guard":       cmdGuard,
	}
	f, ok := cmds[os.Args[1]]
	if !ok {
		die("unknown subcommand %q", os.Args[1])
	}
	if err := f(os.Args[2:]); err != nil {
		die("%s: %v", os.Args[1], err)
	}
}

func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "rssprobe: "+format+"\n", a...)
	os.Exit(1)
}

// ---------------------------------------------------------------- workspace guards

// resolveExisting resolves symlinks in the deepest existing ancestor of an
// absolute, cleaned path and re-appends the not-yet-existing remainder.
func resolveExisting(abs string) (string, error) {
	cur, rest := abs, ""
	for {
		if _, err := os.Lstat(cur); err == nil {
			r, err := filepath.EvalSymlinks(cur)
			if err != nil {
				return "", err
			}
			return filepath.Join(r, rest), nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", fmt.Errorf("no existing ancestor of %s", abs)
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// underWS returns the resolved p if it lies strictly below ws/sub.
func underWS(p, sub string) (string, error) {
	if sub == "" || strings.ContainsAny(sub, "/.") {
		return "", fmt.Errorf("bad workspace area %q", sub)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	r, err := resolveExisting(abs)
	if err != nil {
		return "", err
	}
	// Every caller gets the ownership/mode/no-symlink check on ws and the area.
	if err := secureDirs(ws, filepath.Join(ws, sub)); err != nil {
		return "", err
	}
	base, err := resolveExisting(filepath.Join(ws, sub))
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(r, base+string(filepath.Separator)) {
		return "", fmt.Errorf("refusing %s: not under %s", p, filepath.Join(ws, sub))
	}
	return r, nil
}

func underAny(p string, subs ...string) (string, error) {
	var last error
	for _, s := range subs {
		r, err := underWS(p, s)
		if err == nil {
			return r, nil
		}
		last = err
	}
	return "", last
}

var treeAreas = []string{"synth", "synth-small", "testbed", "selfcheck"}

func checkDirInfo(fi fs.FileInfo, uid int) error {
	if fi.Mode()&fs.ModeSymlink != 0 {
		return errors.New("is a symlink")
	}
	if !fi.IsDir() {
		return errors.New("not a directory")
	}
	if fi.Mode().Perm() != 0o700 {
		return fmt.Errorf("mode %o, want 0700", fi.Mode().Perm())
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || int(st.Uid) != uid {
		return errors.New("not owned by us")
	}
	return nil
}

// secureDir creates p (mode 0700) or checks an existing p is ours, 0700 and
// not a symlink. p must be ws itself or below it.
func secureDir(p string) error {
	if filepath.Clean(p) != ws && !strings.HasPrefix(filepath.Clean(p), ws+"/") {
		return fmt.Errorf("secureDir: %s outside %s", p, ws)
	}
	fi, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		if err := os.Mkdir(p, 0o700); err != nil {
			return err
		}
		fi, err = os.Lstat(p)
	}
	if err != nil {
		return err
	}
	if err := checkDirInfo(fi, os.Getuid()); err != nil {
		return fmt.Errorf("secureDir %s: %w", p, err)
	}
	return nil
}

func secureDirs(ps ...string) error {
	for _, p := range ps {
		if err := secureDir(p); err != nil {
			return err
		}
	}
	return nil
}

func checkName(n string) error {
	if !nameRe.MatchString(n) {
		return fmt.Errorf("name %q must match %s", n, nameRe)
	}
	return nil
}

// cleanEnv strips DCFH_* and GO* so runs use defaults unless asked.
func cleanEnv() (env, removed []string) {
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "DCFH_") || strings.HasPrefix(k, "GO") {
			removed = append(removed, k)
			continue
		}
		env = append(env, kv)
	}
	return env, removed
}

// ---------------------------------------------------------------- copy + manifest

func copyTree(src, dst string) error {
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("copy target %s exists", dst)
	}
	out, err := exec.Command("cp", "-a", "--reflink=auto", "--", src, dst).CombinedOutput()
	if err != nil {
		return fmt.Errorf("cp: %v: %s", err, out)
	}
	return nil
}

type mEntry struct {
	Rel  string `json:"rel"`
	Size int64  `json:"size"`
	Sha  string `json:"sha256"`
}

func fileSha(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func manifest(dir string) ([]mEntry, error) {
	var out []mEntry
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("non-regular file %s", p)
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		sum, err := fileSha(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out = append(out, mEntry{rel, fi.Size(), sum})
		return nil
	})
	return out, err
}

func sameManifest(a, b []mEntry) error {
	if len(a) != len(b) {
		return fmt.Errorf("file count %d != %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			return fmt.Errorf("mismatch at %s", a[i].Rel)
		}
	}
	return nil
}

func writeJSON(p string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(b, '\n'), 0o600)
}

func readJSON(p string, v any) error {
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func saveDir(name string) (string, error) {
	if err := checkName(name); err != nil {
		return "", err
	}
	if err := secureDirs(ws, filepath.Join(ws, "saves")); err != nil {
		return "", err
	}
	return underWS(filepath.Join(ws, "saves", name), "saves")
}

func cmdMetasave(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: metasave NAME META")
	}
	dst, err := saveDir(args[0])
	if err != nil {
		return err
	}
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("save %s already exists", args[0])
	}
	if err := secureDir(dst); err != nil {
		return err
	}
	if err := copyTree(args[1], filepath.Join(dst, "data")); err != nil {
		return err
	}
	m, err := manifest(filepath.Join(dst, "data"))
	if err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dst, "manifest.json"), m); err != nil {
		return err
	}
	fmt.Printf("saved %s: %d files\n", args[0], len(m))
	return nil
}

func cmdMetarestore(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: metarestore NAME META")
	}
	src, err := saveDir(args[0])
	if err != nil {
		return err
	}
	meta, err := underAny(args[1], treeAreas...)
	if err != nil {
		return err
	}
	var want []mEntry
	if err := readJSON(filepath.Join(src, "manifest.json"), &want); err != nil {
		return err
	}
	have, err := manifest(filepath.Join(src, "data"))
	if err != nil {
		return err
	}
	if err := sameManifest(want, have); err != nil {
		return fmt.Errorf("save %s is corrupt: %w", args[0], err)
	}
	if err := os.RemoveAll(meta); err != nil {
		return err
	}
	if err := copyTree(filepath.Join(src, "data"), meta); err != nil {
		return err
	}
	got, err := manifest(meta)
	if err != nil {
		return err
	}
	if err := sameManifest(want, got); err != nil {
		return fmt.Errorf("restore check: %w", err)
	}
	fmt.Printf("restored %s: %d files\n", args[0], len(got))
	return nil
}

// ---------------------------------------------------------------- path histogram + generator

type pathHist struct {
	BucketWidth int     `json:"bucket_width"`
	Counts      []int64 `json:"counts"`
	Total       int64   `json:"total"`
	MeanLen     float64 `json:"mean_len"`
	MaxLen      int     `json:"max_len"`
	IndexBytes  int64   `json:"index_bytes"` // Σ entry sizes + header
}

func entrySize(pathLen int) int64 {
	t := entryBase + pathLen + 1
	return int64(t + (8-t%8)%8)
}

func cmdPathhist(args []string) error {
	fl := flag.NewFlagSet("pathhist", flag.ContinueOnError)
	out := fl.String("out", "", "output JSON (aggregate counts only)")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if *out == "" || filepath.Base(*out) != "pathhist.json" {
		return errors.New("--out must name a pathhist.json")
	}
	h := pathHist{BucketWidth: 10, IndexBytes: headerSize}
	var sum int64
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		n := len(sc.Bytes())
		b := n / h.BucketWidth
		for len(h.Counts) <= b {
			h.Counts = append(h.Counts, 0)
		}
		h.Counts[b]++
		h.Total++
		sum += int64(n)
		h.IndexBytes += entrySize(n)
		h.MaxLen = max(h.MaxLen, n)
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if h.Total == 0 {
		return errors.New("no paths on stdin")
	}
	h.MeanLen = float64(sum) / float64(h.Total)
	fmt.Printf("paths=%d mean=%.1f max=%d index_bytes=%d\n", h.Total, h.MeanLen, h.MaxLen, h.IndexBytes)
	return writeJSON(*out, h)
}

// histLengths spreads n path lengths over the histogram buckets in proportion
// to their counts, uniform within a bucket, then shuffles them.
func histLengths(h pathHist, n int, rng *rand.Rand) []int {
	lens := make([]int, 0, n)
	var acc float64
	for b, c := range h.Counts {
		acc += float64(c) * float64(n) / float64(h.Total)
		for float64(len(lens)) < math.Round(acc) {
			l := b*h.BucketWidth + rng.IntN(h.BucketWidth)
			lens = append(lens, max(l, minGenLen))
		}
	}
	for len(lens) < n {
		lens = append(lens, max(int(h.MeanLen), minGenLen))
	}
	lens = lens[:n]
	rng.Shuffle(n, func(i, j int) { lens[i], lens[j] = lens[j], lens[i] })
	return lens
}

const minGenLen = 20 // "a000/b000/f0000000_x"

// genPath builds a unique path of exactly l bytes for entry i. Components stay
// below NAME_MAX by turning every 200th byte of the name into a separator.
func genPath(i, l int, rng *rand.Rand) string {
	d := i / 1000
	prefix := fmt.Sprintf("a%03d/b%03d/f%07d_", d/1000%1000, d%1000, i)
	b := []byte(prefix)
	for len(b) < l {
		if (len(b)-10)%200 == 199 {
			b = append(b, '/')
			continue
		}
		b = append(b, byte('a'+rng.IntN(26)))
	}
	if b[len(b)-1] == '/' {
		b[len(b)-1] = 'z'
	}
	return string(b)
}

func fileRNG(seed uint64, i int, salt uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed^salt, uint64(i)))
}

func fileContent(seed uint64, i int, salt uint64) []byte {
	r := fileRNG(seed, i, salt)
	b := make([]byte, r.IntN(4097))
	for k := range b {
		b[k] = byte(r.Uint32())
	}
	return b
}

var genBase = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

type genInfo struct {
	Seed          uint64  `json:"seed"`
	Entries       int     `json:"entries"`
	MeanLen       float64 `json:"mean_len"`
	PredictedSize int64   `json:"predicted_main_idx"`
	HistEstimate  int64   `json:"hist_estimate_main_idx"`
}

// histEstimate predicts main.idx size for n entries from the histogram alone.
func histEstimate(h pathHist, n int) int64 {
	var per float64
	for b, c := range h.Counts {
		var s int64
		for k := 0; k < h.BucketWidth; k++ {
			s += entrySize(max(b*h.BucketWidth+k, minGenLen))
		}
		per += float64(c) / float64(h.Total) * float64(s) / float64(h.BucketWidth)
	}
	return headerSize + int64(per*float64(n))
}

func cmdGen(args []string) error {
	fl := flag.NewFlagSet("gen", flag.ContinueOnError)
	seed := fl.Uint64("seed", 33, "seed")
	n := fl.Int("entries", 0, "entries")
	histPath := fl.String("hist", "", "pathhist.json")
	outArg := fl.String("out", "", "tree dir (under ws)")
	refSize := fl.Int64("ref-size", refIndexSize, "required main.idx size ±25% (0 = no check)")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if *n <= 0 || *histPath == "" || *outArg == "" {
		return errors.New("need --entries, --hist, --out")
	}
	out, err := underAny(*outArg, treeAreas...)
	if err != nil {
		return err
	}
	if ents, err := os.ReadDir(out); err == nil && len(ents) > 0 {
		return fmt.Errorf("%s is not empty", out)
	}
	var h pathHist
	if err := readJSON(*histPath, &h); err != nil {
		return err
	}
	rng := rand.New(rand.NewPCG(*seed, 0))
	lens := histLengths(h, *n, rng)
	gi := genInfo{Seed: *seed, Entries: *n, PredictedSize: headerSize, HistEstimate: histEstimate(h, *n)}
	var sum int
	for _, l := range lens {
		gi.PredictedSize += entrySize(l)
		sum += l
	}
	gi.MeanLen = float64(sum) / float64(*n)
	fmt.Printf("predicted main.idx %d bytes (hist estimate %d), mean path %.1f\n", gi.PredictedSize, gi.HistEstimate, gi.MeanLen)
	if *refSize > 0 && math.Abs(float64(gi.PredictedSize-*refSize)) > 0.25*float64(*refSize) {
		return fmt.Errorf("prediction %d outside ±25%% of %d", gi.PredictedSize, *refSize)
	}
	parent := filepath.Dir(out)
	var st syscall.Statfs_t
	if err := syscall.Statfs(parent, &st); err != nil {
		return err
	}
	if need := uint64(*n) * 8192; st.Bavail*uint64(st.Bsize) < need {
		return fmt.Errorf("need %d free bytes, have %d", need, st.Bavail*uint64(st.Bsize))
	}
	if st.Files > 0 && st.Ffree < uint64(*n)*11/10 {
		return fmt.Errorf("need %d free inodes, have %d", *n*11/10, st.Ffree)
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		return err
	}
	paths := make([]string, *n)
	for i := range paths {
		paths[i] = genPath(i, lens[i], rng)
	}
	if err := writeFiles(out, paths, *seed); err != nil {
		return err
	}
	return writeJSON(filepath.Join(parent, "gen.json"), gi)
}

func writeFiles(root string, paths []string, seed uint64) error {
	var dirs sync.Map
	jobs := make(chan int, 1024)
	errc := make(chan error, 1)
	var wg sync.WaitGroup
	for w := 0; w < 16; w++ {
		wg.Go(func() {
			for i := range jobs {
				p := filepath.Join(root, paths[i])
				d := filepath.Dir(p)
				if _, ok := dirs.Load(d); !ok {
					if err := os.MkdirAll(d, 0o700); err != nil {
						sendErr(errc, err)
						continue
					}
					dirs.Store(d, true)
				}
				if err := os.WriteFile(p, fileContent(seed, i, 0), 0o600); err != nil {
					sendErr(errc, err)
					continue
				}
				mt := genBase.Add(time.Duration(i) * time.Second)
				if err := os.Chtimes(p, mt, mt); err != nil {
					sendErr(errc, err)
				}
			}
		})
	}
	for i := range paths {
		if i%250000 == 0 {
			fmt.Printf("  %d/%d\n", i, len(paths))
		}
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	select {
	case err := <-errc:
		return err
	default:
		return nil
	}
}

func sendErr(c chan error, err error) {
	select {
	case c <- err:
	default:
	}
}

type mutateInfo struct {
	EntriesBefore int `json:"entries_before"`
	Modified      int `json:"modified"`
	Added         int `json:"added"`
	Deleted       int `json:"deleted"`
}

func listTree(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".dcfh" {
			return filepath.SkipDir
		}
		if d.Type().IsRegular() {
			rel, _ := filepath.Rel(root, p)
			out = append(out, rel)
		}
		return nil
	})
	sort.Strings(out)
	return out, err
}

func cmdMutate(args []string) error {
	fl := flag.NewFlagSet("mutate", flag.ContinueOnError)
	seed := fl.Uint64("seed", 33, "seed")
	frac := fl.Float64("fraction", 0.10, "fraction of entries changed (8:1:1 modified:added:deleted)")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if fl.NArg() != 1 {
		return errors.New("usage: mutate [--seed N] [--fraction F] TREE")
	}
	tree, err := underAny(fl.Arg(0), treeAreas...)
	if err != nil {
		return err
	}
	marker := filepath.Join(filepath.Dir(tree), ".mutated")
	mf, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("already mutated or marker unwritable: %w", err)
	}
	mf.Close()
	files, err := listTree(tree)
	if err != nil {
		return err
	}
	rng := rand.New(rand.NewPCG(*seed, 1))
	perm := rng.Perm(len(files))
	mi := mutateInfo{EntriesBefore: len(files)}
	nMod := int(math.Round(*frac * 0.8 * float64(len(files))))
	nOne := int(math.Round(*frac * 0.1 * float64(len(files))))
	t2 := genBase.Add(400 * 24 * time.Hour)
	for k, idx := range perm[:nMod+nOne] {
		p := filepath.Join(tree, files[idx])
		if k < nMod {
			b := append(fileContent(*seed, idx, 0x5eed), 'm')
			if err := os.WriteFile(p, b, 0o600); err != nil {
				return err
			}
			mt := t2.Add(time.Duration(k) * time.Second)
			if err := os.Chtimes(p, mt, mt); err != nil {
				return err
			}
			mi.Modified++
		} else {
			if err := os.Remove(p); err != nil {
				return err
			}
			mi.Deleted++
		}
	}
	for k, idx := range perm[nMod+nOne : nMod+2*nOne] {
		p := filepath.Join(tree, filepath.Dir(files[idx]), fmt.Sprintf("n%07d_added", k))
		if err := os.WriteFile(p, fileContent(*seed, k, 0xadd), 0o600); err != nil {
			return err
		}
		mi.Added++
	}
	fmt.Printf("modified=%d added=%d deleted=%d of %d\n", mi.Modified, mi.Added, mi.Deleted, mi.EntriesBefore)
	return writeJSON(filepath.Join(filepath.Dir(tree), "mutate.json"), mi)
}

// ---------------------------------------------------------------- /proc + pprof parsers

type procStatus struct{ VmRSS, RssAnon, RssFile, RssShmem int64 }

// kbLine parses "Key:   1234 kB" into bytes.
func kbLine(v string) (int64, error) {
	f := strings.Fields(v)
	if len(f) != 2 || f[1] != "kB" {
		return 0, fmt.Errorf("bad kB value %q", v)
	}
	n, err := strconv.ParseInt(f[0], 10, 64)
	return n * 1024, err
}

func parseStatus(s string) (procStatus, error) {
	var ps procStatus
	want := map[string]*int64{"VmRSS": &ps.VmRSS, "RssAnon": &ps.RssAnon, "RssFile": &ps.RssFile, "RssShmem": &ps.RssShmem}
	seen := 0
	for _, line := range strings.Split(s, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if p, hit := want[k]; ok && hit {
			n, err := kbLine(v)
			if err != nil {
				return ps, err
			}
			*p = n
			seen++
		}
	}
	if seen != len(want) {
		return ps, fmt.Errorf("status: %d of %d fields", seen, len(want))
	}
	return ps, nil
}

var mapHdr = regexp.MustCompile(`^[0-9a-f]+-[0-9a-f]+ \S+ \S+ \S+ \S+\s*(.*)$`)

// parseSmaps sums Rss of mappings whose file lies under dir (incl. "(deleted)").
func parseSmaps(r io.Reader, dir string) (total int64, per map[string]int64, err error) {
	per = map[string]int64{}
	cur := ""
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if m := mapHdr.FindStringSubmatch(line); m != nil {
			p := strings.TrimSuffix(m[1], " (deleted)")
			cur = ""
			if strings.HasPrefix(p, dir+"/") {
				cur = filepath.Base(p)
				if p != m[1] {
					cur += " (deleted)"
				}
			}
			continue
		}
		if cur != "" && strings.HasPrefix(line, "Rss:") {
			n, err := kbLine(strings.TrimPrefix(line, "Rss:"))
			if err != nil {
				return 0, nil, err
			}
			per[cur] += n
			total += n
		}
	}
	return total, per, sc.Err()
}

type memStats struct {
	HeapInuse, HeapIdle, HeapReleased, StackInuse, MSpanInuse, MCacheInuse int64
	GCSys, OtherSys, BuckHashSys, NumGC, NextGC                            int64
}

// parseMemStats reads the runtime.MemStats tail of heap?debug=1
// (runtime/pprof writeHeapInternal). Stack/MSpan/MCache print "inuse / sys".
func parseMemStats(s string) (memStats, error) {
	var m memStats
	want := map[string]*int64{
		"HeapInuse": &m.HeapInuse, "HeapIdle": &m.HeapIdle, "HeapReleased": &m.HeapReleased,
		"Stack": &m.StackInuse, "MSpan": &m.MSpanInuse, "MCache": &m.MCacheInuse,
		"GCSys": &m.GCSys, "OtherSys": &m.OtherSys, "BuckHashSys": &m.BuckHashSys, "NumGC": &m.NumGC, "NextGC": &m.NextGC,
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(s, "\n") {
		k, v, ok := strings.Cut(strings.TrimPrefix(line, "# "), " = ")
		if p, hit := want[k]; ok && hit && !seen[k] {
			v, _, _ = strings.Cut(v, " / ")
			n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return m, fmt.Errorf("MemStats %s: %w", k, err)
			}
			*p = n
			seen[k] = true
		}
	}
	for k := range want {
		if !seen[k] {
			return m, fmt.Errorf("MemStats field %s missing", k)
		}
	}
	return m, nil
}

var phaseRules = []struct {
	name string
	re   *regexp.Regexp
}{
	{"load", regexp.MustCompile(`[.)](collectEntryRefs|parseTrackedEntries|loadIndexShared)\+0x`)},
	{"walk", regexp.MustCompile(`[.)]scanPathRecursive\+0x`)},
	{"compare", regexp.MustCompile(`[.)]hwangLin\+0x`)},
	{"hash", regexp.MustCompile(`[.)](HashFile|HashFileInterruptible)\+0x`)},
	{"write", regexp.MustCompile(`[.)](WriteSerialised|Serialise)\+0x`)},
}

func inferPhases(goroutines string) string {
	var hits []string
	for _, r := range phaseRules {
		if r.re.MatchString(goroutines) {
			hits = append(hits, r.name)
		}
	}
	if len(hits) == 0 {
		return "unknown"
	}
	return strings.Join(hits, ",")
}

// ---------------------------------------------------------------- run

type runMeta struct {
	Label        string            `json:"label"`
	Meta         string            `json:"meta"`
	Root         string            `json:"root"`
	Tick         string            `json:"tick"`
	Pprof        bool              `json:"pprof"`
	Version      string            `json:"version"`
	Unit         string            `json:"unit"`
	MemoryMax    string            `json:"memory_max"`
	EnvRemoved   []string          `json:"env_removed"`
	EnvAdded     []string          `json:"env_added"`
	GoKnobs      map[string]string `json:"go_knobs"`
	Start        time.Time         `json:"start"`
	Elapsed      float64           `json:"elapsed_s"`
	ExitCode     int               `json:"exit_code"`
	Signal       string            `json:"signal,omitempty"`
	Result       string            `json:"result"` // ok | invalid | oom
	Reason       string            `json:"reason,omitempty"`
	Valid        bool              `json:"valid"`
	MaxrssBytes  int64             `json:"maxrss_bytes"`
	MemoryPeak   int64             `json:"memory_peak_bytes"` // upper bound, includes page cache
	OOMKill      int64             `json:"oom_kill"`
	Ticks        int               `json:"ticks"`
	PprofMissing int               `json:"pprof_missing_ticks"`
	PeakNumGC    int64             `json:"peak_heap_numgc"`
	FileCount    int64             `json:"file_count"`
	MainIdxSize  int64             `json:"main_idx_size"`
	Changes      *mutateInfo       `json:"changes,omitempty"`
	StderrLines  int               `json:"stderr_lines"`
	Testbed      bool              `json:"testbed"`
}

var csvHeader = []string{"t", "comm", "vmrss", "rss_anon", "rss_file", "rss_shmem", "rollup_rss", "idx_rss", "mem_peak",
	"pprof_ok", "heap_inuse", "heap_idle", "heap_released", "stack_inuse", "mspan_inuse", "mcache_inuse",
	"gc_sys", "other_sys", "buckhash_sys", "num_gc", "next_gc", "phases", "idx_detail"}

type envFlags []string

func (e *envFlags) String() string     { return strings.Join(*e, ",") }
func (e *envFlags) Set(v string) error { *e = append(*e, v); return nil }

var envKeyRe = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

func dcfhRunning() (bool, error) {
	ms, err := filepath.Glob("/proc/[0-9]*/comm")
	if err != nil {
		return false, err
	}
	for _, m := range ms {
		b, err := os.ReadFile(m)
		if err == nil && strings.TrimSpace(string(b)) == "dcfh" {
			return true, nil
		}
	}
	return false, nil
}

// configRoot returns [repository] root from a meta dir's config ("" if none).
func configRoot(meta string) (string, error) {
	b, err := os.ReadFile(filepath.Join(meta, "config"))
	if err != nil {
		return "", err
	}
	section := ""
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.Trim(line, "[]")
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && section == "repository" && strings.TrimSpace(k) == "root" {
			return strings.TrimSpace(v), nil
		}
	}
	return "", nil
}

func checkRoot(meta, root string) error {
	cr, err := configRoot(meta)
	if err != nil {
		return err
	}
	if filepath.Base(meta) == ".dcfh" {
		if filepath.Dir(meta) != root || (cr != "" && cr != root) {
			return fmt.Errorf("internal meta dir %s does not belong to root %s", meta, root)
		}
		return nil
	}
	// dcfhDir relies on discovery resolving a *.dcfh cwd (ResolveRepository).
	if !strings.HasSuffix(filepath.Base(meta), ".dcfh") {
		return fmt.Errorf("external meta dir %s must be named *.dcfh", meta)
	}
	if cr != root {
		return fmt.Errorf("external meta dir %s: config root %q != --root %q", meta, cr, root)
	}
	return nil
}

func dcfhVersion() (string, error) {
	env, _ := cleanEnv()
	c := exec.Command(dcfhBin, "--version")
	c.Env = env
	out, err := c.Output()
	return strings.TrimSpace(string(out)), err
}

func httpGet(cl *http.Client, path string) ([]byte, error) {
	resp, err := cl.Get("http://" + pprofAddr + path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s: %s", path, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// ownsPort reports whether pid holds the listen socket on pprofPort.
func ownsPort(pid int) bool {
	inodes := map[string]bool{}
	for _, f := range []string{"tcp", "tcp6"} {
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/net/%s", pid, f))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n")[1:] {
			fs := strings.Fields(line)
			if len(fs) > 9 && strings.HasSuffix(fs[1], fmt.Sprintf(":%04X", pprofPort)) && fs[3] == "0A" {
				inodes[fs[9]] = true
			}
		}
	}
	fds, _ := filepath.Glob(fmt.Sprintf("/proc/%d/fd/*", pid))
	for _, fd := range fds {
		l, err := os.Readlink(fd)
		if err == nil && strings.HasPrefix(l, "socket:[") && inodes[strings.Trim(l[7:], "[]")] {
			return true
		}
	}
	return false
}

func readInt(p string) int64 {
	b, err := os.ReadFile(p)
	if err != nil {
		return -1
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return -1
	}
	return n
}

func oomKills(cg string) int64 {
	b, err := os.ReadFile(filepath.Join(cg, "memory.events"))
	if err != nil {
		return -1
	}
	for _, line := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(line, " "); ok && k == "oom_kill" {
			n, _ := strconv.ParseInt(v, 10, 64)
			return n
		}
	}
	return -1
}

func cgroupDir(pid int) string {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if p, ok := strings.CutPrefix(line, "0::"); ok {
			return filepath.Join("/sys/fs/cgroup", p)
		}
	}
	return ""
}

func nextRunDir(label string) (string, error) {
	base := filepath.Join(ws, "runs", label)
	if err := secureDirs(ws, filepath.Join(ws, "runs"), base); err != nil {
		return "", err
	}
	for i := 1; i < 1000; i++ {
		d := filepath.Join(base, fmt.Sprintf("r%02d", i))
		if _, err := os.Lstat(d); errors.Is(err, fs.ErrNotExist) {
			if _, err := underWS(d, "runs"); err != nil {
				return "", err
			}
			return d, secureDir(d)
		}
	}
	return "", errors.New("too many runs")
}

func cmdRun(args []string) error {
	fl := flag.NewFlagSet("run", flag.ContinueOnError)
	label := fl.String("label", "", "run label")
	metaArg := fl.String("meta", "", "meta dir (under ws)")
	root := fl.String("root", "", "repository root")
	tick := fl.Duration("tick", time.Second, "sample interval")
	noPprof := fl.Bool("no-pprof", false, "no pprof server (overhead baseline)")
	save := fl.String("save", "", "meta save the run was restored from (change-count diff base)")
	expect := fl.String("expect-changes", "", "mutate.json to check change counts against")
	testbed := fl.Bool("testbed", false, "test-bed run (deletions >5% invalid; redacted stderr)")
	memMax := fl.String("memory-max", "32G", "scope MemoryMax (test-only override)")
	var extraEnv envFlags
	fl.Var(&extraEnv, "env", "K=V added after stripping (repeatable)")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if err := checkName(*label); err != nil {
		return err
	}
	if *metaArg == "" || *root == "" {
		return errors.New("need --meta and --root")
	}
	meta, err := underAny(*metaArg, treeAreas...)
	if err != nil {
		return err
	}
	// Pre-flight.
	if running, err := dcfhRunning(); err != nil || running {
		return fmt.Errorf("a dcfh process is running (err=%v)", err)
	}
	if !*noPprof {
		l, err := net.Listen("tcp", pprofAddr)
		if err != nil {
			return fmt.Errorf("pprof port busy: %w", err)
		}
		l.Close()
	}
	if err := checkRoot(meta, *root); err != nil {
		return err
	}
	ver, err := dcfhVersion()
	if err != nil || !strings.Contains(ver, wantVersion) {
		return fmt.Errorf("dcfh version %q (err=%v), want %s", ver, err, wantVersion)
	}
	env, removed := cleanEnv()
	var added []string
	if !*noPprof {
		env = append(env, "DCFH_PPROF=1")
		added = append(added, "DCFH_PPROF")
	}
	knobs := map[string]string{"GOGC": "default(100)", "GOMEMLIMIT": "default(off)", "GOMAXPROCS": fmt.Sprintf("default(%d)", runtime.NumCPU())}
	for _, kv := range extraEnv {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || !envKeyRe.MatchString(k) {
			return fmt.Errorf("bad --env %q", kv)
		}
		env = append(env, kv)
		added = append(added, k)
		if _, isKnob := knobs[k]; isKnob {
			knobs[k] = v
		}
	}
	runDir, err := nextRunDir(*label)
	if err != nil {
		return err
	}
	rm := runMeta{Label: *label, Meta: meta, Root: *root, Tick: tick.String(), Pprof: !*noPprof, Version: ver,
		MemoryMax: *memMax, EnvRemoved: removed, EnvAdded: added, GoKnobs: knobs, Testbed: *testbed || *root == testbedRoot}
	rm.Unit = fmt.Sprintf("rssprobe-%s-%d", *label, time.Now().UnixNano())
	argv := []string{dcfhBin, "--json", "--meta-dir", meta, "update"}

	stdout, err := os.OpenFile(filepath.Join(runDir, "stdout.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer stdout.Close()
	stderr, err := os.OpenFile(filepath.Join(runDir, "stderr.txt"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer stderr.Close()
	tl, err := os.OpenFile(filepath.Join(runDir, "timeline.csv"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer tl.Close()
	cw := csv.NewWriter(tl)
	_ = cw.Write(csvHeader)

	cmd := exec.Command("systemd-run", append([]string{"--user", "--scope", "-q", "--unit=" + rm.Unit,
		"-p", "MemoryMax=" + *memMax, "-p", "MemorySwapMax=0", "--"}, argv...)...)
	cmd.Dir = dcfhDir(meta, *root)
	cmd.Env = env
	var preIdx fs.FileInfo
	if fi, err := os.Stat(filepath.Join(meta, "main.idx")); err == nil {
		preIdx = fi
	}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	rm.Start = time.Now()
	if err := cmd.Start(); err != nil {
		return err
	}
	pid := cmd.Process.Pid
	defer exec.Command("systemctl", "--user", "stop", rm.Unit+".scope").Run() //nolint:errcheck // best effort

	cl := &http.Client{Timeout: *tick / 2}
	ticker := time.NewTicker(*tick)
	defer ticker.Stop()
	owned := *noPprof
	var cg string
	var peakSaved, lastMemPeak, lastOOM int64 = 0, -1, 0
	var ws4 syscall.WaitStatus
	var ru syscall.Rusage
	abort := ""
	for tickN := 0; ; tickN++ {
		wpid, werr := syscall.Wait4(pid, &ws4, syscall.WNOHANG, &ru)
		if werr != nil {
			return werr
		}
		if wpid == pid {
			break
		}
		t := time.Since(rm.Start).Seconds()
		commB, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
		comm := strings.TrimSpace(string(commB))
		statusB, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		if err != nil {
			<-ticker.C
			continue
		}
		ps, err := parseStatus(string(statusB))
		if err != nil {
			<-ticker.C
			continue
		}
		if comm == "dcfh" && cg == "" {
			cg = cgroupDir(pid)
		}
		row := map[string]string{"t": fmt.Sprintf("%.3f", t), "comm": comm,
			"vmrss": i64(ps.VmRSS), "rss_anon": i64(ps.RssAnon), "rss_file": i64(ps.RssFile), "rss_shmem": i64(ps.RssShmem)}
		if rb, err := os.ReadFile(fmt.Sprintf("/proc/%d/smaps_rollup", pid)); err == nil {
			for _, line := range strings.Split(string(rb), "\n") {
				if v, ok := strings.CutPrefix(line, "Rss:"); ok {
					n, _ := kbLine(v)
					row["rollup_rss"] = i64(n)
				}
			}
		}
		if *tick >= time.Second || tickN%4 == 0 {
			if f, err := os.Open(fmt.Sprintf("/proc/%d/smaps", pid)); err == nil {
				tot, per, err := parseSmaps(f, meta)
				f.Close()
				if err == nil {
					row["idx_rss"] = i64(tot)
					row["idx_detail"] = idxDetail(per)
				}
			}
		}
		if cg != "" {
			if v := readInt(filepath.Join(cg, "memory.peak")); v >= 0 {
				lastMemPeak = v
			}
			if v := oomKills(cg); v >= 0 {
				lastOOM = v
			}
			row["mem_peak"] = i64(lastMemPeak)
		}
		if !owned && comm == "dcfh" {
			if b, err := httpGet(cl, "/debug/pprof/cmdline"); err == nil &&
				string(b) == strings.Join(argv, "\x00") && ownsPort(pid) {
				owned = true
			}
		}
		if !owned && time.Since(rm.Start) > 5*time.Second {
			abort = "pprof ownership not confirmed within 5s"
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
		row["pprof_ok"] = "0"
		if owned && !*noPprof {
			hb, herr := httpGet(cl, "/debug/pprof/heap?debug=1")
			gb, gerr := httpGet(cl, "/debug/pprof/goroutine?debug=1")
			var ms memStats
			if herr == nil {
				ms, herr = parseMemStats(string(hb))
			}
			if herr == nil && gerr == nil {
				row["pprof_ok"] = "1"
				row["heap_inuse"], row["heap_idle"], row["heap_released"] = i64(ms.HeapInuse), i64(ms.HeapIdle), i64(ms.HeapReleased)
				row["stack_inuse"], row["mspan_inuse"], row["mcache_inuse"] = i64(ms.StackInuse), i64(ms.MSpanInuse), i64(ms.MCacheInuse)
				row["gc_sys"], row["other_sys"], row["buckhash_sys"], row["num_gc"] = i64(ms.GCSys), i64(ms.OtherSys), i64(ms.BuckHashSys), i64(ms.NumGC)
				row["next_gc"] = i64(ms.NextGC)
				row["phases"] = inferPhases(string(gb))
				if ps.VmRSS > peakSaved+peakSaved/100 {
					if pb, err := httpGet(cl, "/debug/pprof/heap"); err == nil {
						if atomicWrite(filepath.Join(runDir, "heap-peak.pb.gz"), pb) == nil &&
							atomicWrite(filepath.Join(runDir, "goroutine-peak.txt"), gb) == nil {
							peakSaved = ps.VmRSS
							rm.PeakNumGC = ms.NumGC
						}
					}
				}
			} else {
				rm.PprofMissing++
			}
		}
		rec := make([]string, len(csvHeader))
		for i, h := range csvHeader {
			rec[i] = row[h]
		}
		_ = cw.Write(rec)
		cw.Flush()
		rm.Ticks++
		<-ticker.C
	}
	rm.Elapsed = time.Since(rm.Start).Seconds()
	if cg != "" {
		if v := readInt(filepath.Join(cg, "memory.peak")); v >= 0 {
			lastMemPeak = v
		}
		if v := oomKills(cg); v >= 0 {
			lastOOM = v
		}
	}
	rm.MemoryPeak, rm.OOMKill = lastMemPeak, lastOOM
	rm.MaxrssBytes = ru.Maxrss * 1024
	rm.ExitCode = ws4.ExitStatus()
	rm.Result, rm.Valid = "ok", true
	// The scope's cgroup is usually gone by the time we reap and the last tick
	// predates the kill, so neither oom_kill nor memory.peak is reliable here.
	// A SIGKILL we did not send can only come from the cgroup OOM killer on
	// this single-user host; the evidence is recorded alongside.
	limit := parseSize(*memMax)
	switch {
	case abort != "":
		rm.Result, rm.Valid, rm.Reason = "invalid", false, abort
	case ws4.Signaled():
		rm.Signal = ws4.Signal().String()
		rm.Result, rm.Valid, rm.Reason = "invalid", false, "signalled"
		if ws4.Signal() == syscall.SIGKILL {
			rm.Result = "oom"
			rm.Reason = fmt.Sprintf("SIGKILL not sent by rssprobe: oom_kill=%d memory.peak=%d of MemoryMax %d", lastOOM, lastMemPeak, limit)
		}
	case rm.ExitCode != 0:
		rm.Result, rm.Valid, rm.Reason = "invalid", false, "non-zero exit"
	case !owned:
		rm.Result, rm.Valid, rm.Reason = "invalid", false, "pprof ownership never confirmed"
	}
	stdout.Close()
	stderr.Close()
	rm.StderrLines = countLines(filepath.Join(runDir, "stderr.txt"))
	if rm.Valid {
		// The write must have landed in META, not in some other discovered repo.
		fi, err := os.Stat(filepath.Join(meta, "main.idx"))
		if err != nil || (preIdx != nil && os.SameFile(fi, preIdx) && fi.ModTime().Equal(preIdx.ModTime())) {
			rm.Valid, rm.Result, rm.Reason = false, "invalid", "META/main.idx was not replaced: update wrote elsewhere"
		}
	}
	if rm.Valid {
		if err := postRun(&rm, runDir, *save, *expect, *testbed, env); err != nil {
			rm.Valid, rm.Result, rm.Reason = false, "invalid", err.Error()
		}
	}
	if err := writeJSON(filepath.Join(runDir, "meta.json"), rm); err != nil {
		return err
	}
	fmt.Printf("%s: result=%s valid=%v maxrss=%s ticks=%d elapsed=%.1fs %s\n", runDir, rm.Result, rm.Valid,
		human(rm.MaxrssBytes), rm.Ticks, rm.Elapsed, rm.Reason)
	return nil
}

// dcfhDir is the cwd for any dcfh child. v0.13.32 update/status/diff/dupes
// have DisableFlagParsing, so the global --meta-dir is ignored and the repo
// is discovered from cwd; inside an external *.dcfh dir, discovery resolves
// that dir (ResolveRepository).
func dcfhDir(meta, root string) string {
	if filepath.Base(meta) != ".dcfh" {
		return meta
	}
	return root
}

func i64(n int64) string { return strconv.FormatInt(n, 10) }

// parseSize reads a systemd size such as "32G" or "16M" (0 if unparsable).
func parseSize(s string) int64 {
	mul := map[byte]int64{'K': 1 << 10, 'M': 1 << 20, 'G': 1 << 30, 'T': 1 << 40}
	if s == "" {
		return 0
	}
	m, ok := mul[s[len(s)-1]]
	if ok {
		s = s[:len(s)-1]
	} else {
		m = 1
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return n * m
}

func idxDetail(per map[string]int64) string {
	keys := make([]string, 0, len(per))
	for k := range per {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, per[k]))
	}
	return strings.Join(parts, ";")
}

func atomicWrite(p string, b []byte) error {
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func countLines(p string) int {
	b, err := os.ReadFile(p)
	if err != nil {
		return -1
	}
	return bytes.Count(b, []byte("\n"))
}

type updateJSON struct {
	Repository string `json:"repository"`
	FileCount  int64  `json:"file_count"`
}

func postRun(rm *runMeta, runDir, save, expect string, testbed bool, env []string) error {
	var uj updateJSON
	if err := readJSON(filepath.Join(runDir, "stdout.json"), &uj); err != nil {
		return fmt.Errorf("update JSON: %w", err)
	}
	if uj.Repository != rm.Root {
		return fmt.Errorf("Repository %q != root %q", uj.Repository, rm.Root)
	}
	rm.FileCount = uj.FileCount
	if fi, err := os.Stat(filepath.Join(rm.Meta, "main.idx")); err == nil {
		rm.MainIdxSize = fi.Size()
	}
	if save == "" {
		return nil
	}
	sd, err := saveDir(save)
	if err != nil {
		return err
	}
	base := filepath.Join(sd, "data", "main.idx")
	if _, err := os.Stat(base); errors.Is(err, fs.ErrNotExist) {
		rm.Changes = &mutateInfo{Added: int(uj.FileCount)} // fresh
	} else {
		ch, err := diffCounts(rm.Meta, rm.Root, base, filepath.Join(rm.Meta, "main.idx"), env)
		if err != nil {
			return err
		}
		rm.Changes = ch
	}
	if expect != "" {
		var want mutateInfo
		if err := readJSON(expect, &want); err != nil {
			return err
		}
		for _, p := range [][2]int{{want.Modified, rm.Changes.Modified}, {want.Added, rm.Changes.Added}, {want.Deleted, rm.Changes.Deleted}} {
			if math.Abs(float64(p[0]-p[1])) > math.Max(1, 0.01*float64(p[0])) {
				return fmt.Errorf("changes %+v do not match mutate.json %+v", *rm.Changes, want)
			}
		}
	}
	if testbed && float64(rm.Changes.Deleted) > 0.05*float64(uj.FileCount) {
		return fmt.Errorf("test-bed deletions %d > 5%% of %d", rm.Changes.Deleted, uj.FileCount)
	}
	return nil
}

// diffCounts streams `dcfh diff --json` and keeps only the list lengths, so
// no path from the test bed is ever written to disk.
func diffCounts(meta, root, left, right string, env []string) (*mutateInfo, error) {
	c := exec.Command(dcfhBin, "--json", "--meta-dir", meta, "diff", left, right)
	c.Dir = dcfhDir(meta, root)
	c.Env = env
	out, err := c.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var errb bytes.Buffer
	c.Stderr = &errb
	if err := c.Start(); err != nil {
		return nil, err
	}
	var res struct {
		Modified []json.RawMessage `json:"modified"`
		Added    []json.RawMessage `json:"added"`
		Deleted  []json.RawMessage `json:"deleted"`
	}
	derr := json.NewDecoder(out).Decode(&res)
	_, _ = io.Copy(io.Discard, out)
	werr := c.Wait()
	if derr != nil || (werr != nil && !isExit1(werr)) {
		return nil, fmt.Errorf("dcfh diff: decode=%v wait=%v stderr_lines=%d", derr, werr, bytes.Count(errb.Bytes(), []byte("\n")))
	}
	return &mutateInfo{Modified: len(res.Modified), Added: len(res.Added), Deleted: len(res.Deleted)}, nil
}

// isExit1: diff-like commands may exit 1 when differences exist.
func isExit1(err error) bool {
	var ee *exec.ExitError
	return errors.As(err, &ee) && ee.ExitCode() == 1
}

func human(n int64) string {
	return fmt.Sprintf("%.1fMiB", float64(n)/(1<<20))
}

// ---------------------------------------------------------------- summarise

type attribution struct {
	Run                         string
	Valid                       bool
	Peak, Maxrss                int64
	A, B, C, D, Gap             int64
	IdxSize                     int64
	Phases                      string
	PeakT                       float64
	PprofRowT                   float64
	MemPeak                     int64
	StderrLines, Ticks, Missing int
	Note                        string
}

func loadTimeline(p string) ([]map[string]string, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil || len(recs) < 2 {
		return nil, fmt.Errorf("timeline %s: %v (%d rows)", p, err, len(recs))
	}
	var rows []map[string]string
	for _, r := range recs[1:] {
		m := map[string]string{}
		for i, h := range recs[0] {
			if i < len(r) {
				m[h] = r[i]
			}
		}
		rows = append(rows, m)
	}
	return rows, nil
}

func num(m map[string]string, k string) int64 {
	n, _ := strconv.ParseInt(m[k], 10, 64)
	return n
}

func attribute(runDir string) (attribution, error) {
	var rm runMeta
	if err := readJSON(filepath.Join(runDir, "meta.json"), &rm); err != nil {
		return attribution{}, err
	}
	at := attribution{Run: runDir, Valid: rm.Valid, Maxrss: rm.MaxrssBytes, IdxSize: rm.MainIdxSize, MemPeak: rm.MemoryPeak,
		StderrLines: rm.StderrLines, Ticks: rm.Ticks, Missing: rm.PprofMissing}
	if !rm.Valid {
		at.Note = rm.Result + ": " + rm.Reason
		return at, nil
	}
	rows, err := loadTimeline(filepath.Join(runDir, "timeline.csv"))
	if err != nil {
		return at, err
	}
	pi := 0
	for i, r := range rows {
		if num(r, "vmrss") > num(rows[pi], "vmrss") {
			pi = i
		}
	}
	peak := rows[pi]
	at.Peak = num(peak, "vmrss")
	at.PeakT, _ = strconv.ParseFloat(peak["t"], 64)
	if math.Abs(float64(at.Peak-at.Maxrss)) > 0.05*float64(at.Maxrss) {
		at.Valid = false
		at.Note = "sampled peak not within 5% of Maxrss; rerun with --tick 250ms"
	}
	if rm.Ticks > 0 && rm.Pprof && float64(rm.PprofMissing) >= 0.10*float64(rm.Ticks) {
		at.Valid = false
		at.Note = strings.TrimPrefix(at.Note+"; pprof missing on >=10% of ticks", "; ")
	}
	nearest := func(ok func(map[string]string) bool) int {
		for d := 0; d < len(rows); d++ {
			for _, i := range []int{pi - d, pi + d} {
				if i >= 0 && i < len(rows) && ok(rows[i]) {
					return i
				}
			}
		}
		return -1
	}
	if ci := nearest(func(r map[string]string) bool { return r["idx_rss"] != "" }); ci >= 0 {
		at.C = num(rows[ci], "idx_rss")
	}
	pr := nearest(func(r map[string]string) bool { return r["pprof_ok"] == "1" })
	if pr < 0 {
		at.Gap = at.Peak - at.C
		if rm.Pprof {
			at.Valid = false
			at.Note = strings.TrimPrefix(at.Note+"; no pprof row", "; ")
		}
		return at, nil
	}
	r := rows[pr]
	at.PprofRowT, _ = strconv.ParseFloat(r["t"], 64)
	at.Phases = r["phases"]
	at.A = num(r, "heap_inuse")
	at.B = num(r, "heap_idle") - num(r, "heap_released")
	at.D = num(r, "stack_inuse") + num(r, "mspan_inuse") + num(r, "mcache_inuse") + num(r, "gc_sys") +
		num(r, "other_sys") + num(r, "buckhash_sys") + (num(peak, "rss_file") - at.C)
	at.Gap = at.Peak - at.A - at.B - at.C - at.D
	return at, nil
}

func mult(n, idx int64) string {
	if idx <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.2f×", float64(n)/float64(idx))
}

func pct(n, d int64) string {
	if d <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(n)/float64(d))
}

func median(xs []int64) int64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]int64(nil), xs...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return s[len(s)/2]
}

func cmdSummarise(args []string) error {
	fl := flag.NewFlagSet("summarise", flag.ContinueOnError)
	redact := fl.Bool("redact", false, "test bed: print stderr line counts only")
	if err := fl.Parse(args); err != nil {
		return err
	}
	var runs []string
	for _, a := range fl.Args() {
		ms, _ := filepath.Glob(filepath.Join(a, "r[0-9]*"))
		if len(ms) == 0 {
			ms = []string{a}
		}
		runs = append(runs, ms...)
	}
	fmt.Println("| run | valid | peak | Maxrss | (a) heap inuse | (b) heap idle | (c) idx maps | (d) runtime+file | gap | phases @peak | note |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|---|")
	byLabel := map[string][][6]int64{}
	var order []string
	for _, r := range runs {
		at, err := attribute(r)
		if err != nil {
			return err
		}
		cell := func(n int64) string {
			return fmt.Sprintf("%s (%s, %s)", human(n), pct(n, at.Peak), mult(n, at.IdxSize))
		}
		fmt.Printf("| %s | %v | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
			strings.TrimPrefix(r, ws+"/runs/"), at.Valid, cell(at.Peak), human(at.Maxrss), cell(at.A), cell(at.B), cell(at.C), cell(at.D), cell(at.Gap), at.Phases, at.Note)
		var rmeta runMeta
		_ = readJSON(filepath.Join(r, "meta.json"), &rmeta)
		if !*redact && !rmeta.Testbed && rmeta.Root != testbedRoot {
			if b, err := os.ReadFile(filepath.Join(r, "stderr.txt")); err == nil && len(b) > 0 {
				fmt.Fprintf(os.Stderr, "--- %s stderr:\n%s", r, b)
			}
		} else {
			fmt.Fprintf(os.Stderr, "%s: stderr %d lines\n", r, at.StderrLines)
		}
		if at.Valid {
			l := filepath.Base(filepath.Dir(r))
			if _, ok := byLabel[l]; !ok {
				order = append(order, l)
			}
			byLabel[l] = append(byLabel[l], [6]int64{at.Peak, at.A, at.B, at.C, at.D, at.Gap})
		}
	}
	fmt.Println()
	fmt.Println("| label | n | peak median (min–max) | (a) | (b) | (c) | (d) | gap |")
	fmt.Println("|---|---|---|---|---|---|---|---|")
	for _, l := range order {
		v := byLabel[l]
		col := func(k int) []int64 {
			out := make([]int64, len(v))
			for i := range v {
				out[i] = v[i][k]
			}
			return out
		}
		pk := col(0)
		mn, mx := pk[0], pk[0]
		for _, x := range pk {
			mn, mx = min(mn, x), max(mx, x)
		}
		fmt.Printf("| %s | %d | %s (%s–%s) | %s | %s | %s | %s | %s |\n", l, len(v), human(median(pk)), human(mn), human(mx),
			human(median(col(1))), human(median(col(2))), human(median(col(3))), human(median(col(4))), human(median(col(5))))
	}
	return nil
}

// ---------------------------------------------------------------- guard

type gEntry struct {
	Rel   string `json:"rel"`
	Mode  string `json:"mode"`
	Size  int64  `json:"size"`
	Mtime int64  `json:"mtime_ns"`
	Sha   string `json:"sha256,omitempty"`
}

type guardState struct {
	Target  string           `json:"target"`
	Taken   time.Time        `json:"taken"`
	Entries []gEntry         `json:"entries"`
	Timers  map[string]int64 `json:"timers_last_us"`
}

type timerInfo struct {
	Next int64  `json:"next"`
	Last int64  `json:"last"`
	Unit string `json:"unit"`
}

func dcfhTimers() ([]timerInfo, error) {
	out, err := exec.Command("systemctl", "--user", "list-timers", "--all", "-o", "json").Output()
	if err != nil {
		return nil, err
	}
	var all []timerInfo
	if err := json.Unmarshal(out, &all); err != nil {
		return nil, err
	}
	var ts []timerInfo
	for _, t := range all {
		if strings.HasPrefix(t.Unit, "dcfh-snapshot@") {
			ts = append(ts, t)
		}
	}
	return ts, nil
}

func walkTarget(target string) ([]gEntry, error) {
	var out []gEntry
	err := filepath.WalkDir(target, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(target, p)
		e := gEntry{Rel: rel, Mode: fi.Mode().String(), Size: fi.Size(), Mtime: fi.ModTime().UnixNano()}
		if d.Type().IsRegular() {
			if e.Sha, err = fileSha(p); err != nil {
				return err
			}
		}
		out = append(out, e)
		return nil
	})
	return out, err
}

func cmdGuard(args []string) error {
	fl := flag.NewFlagSet("guard", flag.ContinueOnError)
	target := fl.String("target", testbedMeta, "dir that must stay unchanged")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if fl.NArg() != 1 || (fl.Arg(0) != "before" && fl.Arg(0) != "after") {
		return errors.New("usage: guard [--target DIR] before|after")
	}
	gdir := filepath.Join(ws, "testbed", "guard")
	if err := secureDirs(ws, filepath.Join(ws, "testbed"), gdir); err != nil {
		return err
	}
	statePath := filepath.Join(gdir, "state.json")
	marker := filepath.Join(gdir, "marker")
	timers, err := dcfhTimers()
	if err != nil {
		return err
	}
	if fl.Arg(0) == "before" {
		if running, err := dcfhRunning(); err != nil || running {
			return fmt.Errorf("a dcfh process is running (err=%v)", err)
		}
		now := time.Now().UnixMicro()
		gs := guardState{Target: *target, Taken: time.Now(), Timers: map[string]int64{}}
		for _, t := range timers {
			if t.Next > 0 && t.Next-now < (2*time.Hour).Microseconds() {
				return fmt.Errorf("timer %s due within 2h", t.Unit)
			}
			gs.Timers[t.Unit] = t.Last
		}
		if err := os.WriteFile(marker, nil, 0o600); err != nil {
			return err
		}
		if gs.Entries, err = walkTarget(*target); err != nil {
			return err
		}
		fmt.Printf("guard before: %d entries recorded\n", len(gs.Entries))
		return writeJSON(statePath, gs)
	}
	var gs guardState
	if err := readJSON(statePath, &gs); err != nil {
		return err
	}
	if gs.Target != *target {
		return fmt.Errorf("state is for %s, not %s", gs.Target, *target)
	}
	mfi, err := os.Stat(marker)
	if err != nil {
		return err
	}
	now, err := walkTarget(*target)
	if err != nil {
		return err
	}
	var detail []string
	before := map[string]gEntry{}
	for _, e := range gs.Entries {
		before[e.Rel] = e
	}
	changed := 0
	for _, e := range now {
		b, ok := before[e.Rel]
		switch {
		case !ok:
			detail = append(detail, "added "+e.Rel)
			changed++
		case b != e:
			detail = append(detail, fmt.Sprintf("changed %s: %+v -> %+v", e.Rel, b, e))
			changed++
		}
		delete(before, e.Rel)
	}
	for rel := range before {
		detail = append(detail, "removed "+rel)
		changed++
	}
	newFiles := 0
	_ = filepath.WalkDir(testbedRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() && p == *target {
			return filepath.SkipDir
		}
		n := d.Name()
		if !d.IsDir() && (strings.Contains(n, "dcfh") || strings.HasSuffix(n, ".idx")) {
			if fi, err := d.Info(); err == nil && fi.ModTime().After(mfi.ModTime()) {
				detail = append(detail, "new/modified under root: "+p)
				newFiles++
			}
		}
		return nil
	})
	fired := []string{}
	for _, t := range timers {
		if t.Last != gs.Timers[t.Unit] {
			fired = append(fired, t.Unit)
		}
	}
	if err := os.WriteFile(filepath.Join(gdir, "after.txt"), []byte(strings.Join(detail, "\n")+"\n"), 0o600); err != nil {
		return err
	}
	verdict := "PASS"
	if changed > 0 || newFiles > 0 {
		verdict = "FAIL"
	}
	fmt.Printf("guard after: %s target_changes=%d new_dcfh_files=%d timers_fired=%v (detail: %s)\n",
		verdict, changed, newFiles, fired, filepath.Join(gdir, "after.txt"))
	return nil
}

// ---------------------------------------------------------------- selfcheck (TC-U1–U8)

type fakeFI struct {
	mode fs.FileMode
	uid  uint32
}

func (f fakeFI) Name() string       { return "x" }
func (f fakeFI) Size() int64        { return 0 }
func (f fakeFI) Mode() fs.FileMode  { return f.mode }
func (f fakeFI) ModTime() time.Time { return time.Time{} }
func (f fakeFI) IsDir() bool        { return f.mode.IsDir() }
func (f fakeFI) Sys() any           { return &syscall.Stat_t{Uid: f.uid} }

const cannedStatus = "Name:\tdcfh\nVmPeak:\t 9000 kB\nVmRSS:\t   3000 kB\nRssAnon:\t    1000 kB\nRssFile:\t    1900 kB\nRssShmem:\t     100 kB\n"

const cannedSmaps = `00400000-00500000 r-xp 00000000 08:01 11 /usr/bin/dcfh
Rss:                 900 kB
7f0000000000-7f0010000000 r--s 00000000 08:01 12 /var/tmp/x/m.dcfh/main.idx (deleted)
Size:             262144 kB
Rss:                 500 kB
7f0010000000-7f0020000000 r--s 00000000 08:01 13 /var/tmp/x/m.dcfh/cache.idx
Rss:                 300 kB
7f0020000000-7f0030000000 r--p 00000000 08:01 14 /var/tmp/x/m.dcfh/main-tmp-1.idx
Rss:                 200 kB
7f0030000000-7f0040000000 rw-p 00000000 00:00 0
Rss:                1000 kB
7f0040000000-7f0050000000 r--s 00000000 08:01 15 /var/tmp/x/m.dcfhx/main.idx
Rss:                  50 kB
`

const cannedHeap = `heap profile: 1: 2 [3: 4] @ heap/1048576
# runtime.MemStats
# Alloc = 1
# HeapInuse = 11
# HeapIdle = 12
# HeapReleased = 13
# HeapObjects = 99
# Stack = 16 / 15
# MSpan = 17 / 1
# MCache = 18 / 2
# BuckHashSys = 19
# GCSys = 20
# OtherSys = 21
# NextGC = 23
# LastGC = 5
# NumGC = 22
# NumForcedGC = 0
`

const gHashIdle = "1 @ 0x1\n#\t0x4f\tgithub.com/m/d/pkg.(*AlgorithmHashManager).hashWorker+0x45\t/x/algorithm_hash_manager.go:308\n"
const gHash = gHashIdle + "1 @ 0x2\n#\t0x50\tgithub.com/m/d/pkg.HashFileInterruptible+0x10\t/x/hash.go:180\n"
const gLoadWalk = "#\t0x1\tgithub.com/m/d/pkg.(*MetaStore).collectEntryRefs+0x9\t/x/index.go:400\n#\t0x2\tgithub.com/m/d/pkg.(*MetaStore).scanPathRecursive+0x1\t/x/scan.go:180\n"

func cmdSelfcheck(args []string) error {
	fails := 0
	check := func(id string, ok bool, format string, a ...any) {
		status := "ok  "
		if !ok {
			status = "FAIL"
			fails++
		}
		fmt.Printf("%s %s: %s\n", status, id, fmt.Sprintf(format, a...))
	}

	// U1
	ps, err := parseStatus(cannedStatus)
	check("U1 status", err == nil && ps == procStatus{3000 << 10, 1000 << 10, 1900 << 10, 100 << 10}, "%+v %v", ps, err)
	_, err = parseStatus("VmRSS:\t 1 kB\n")
	check("U1 truncated status", err != nil, "err=%v", err)
	tot, per, err := parseSmaps(strings.NewReader(cannedSmaps), "/var/tmp/x/m.dcfh")
	check("U1 smaps", err == nil && tot == 1000<<10 && per["main.idx (deleted)"] == 500<<10 && len(per) == 3, "tot=%d per=%v err=%v", tot, per, err)

	// U2
	m, err := parseMemStats(cannedHeap)
	check("U2 memstats", err == nil && m == memStats{11, 12, 13, 16, 17, 18, 20, 21, 19, 22, 23}, "%+v %v", m, err)
	_, err = parseMemStats(strings.Replace(cannedHeap, "# GCSys = 20\n", "", 1))
	check("U2 missing field", err != nil, "err=%v", err)

	// U3
	check("U3 idle worker", inferPhases(gHashIdle) == "unknown", "%s", inferPhases(gHashIdle))
	check("U3 hash", inferPhases(gHash) == "hash", "%s", inferPhases(gHash))
	check("U3 load,walk", inferPhases(gLoadWalk) == "load,walk", "%s", inferPhases(gLoadWalk))
	check("U3 nothing", inferPhases("goroutine 1 [running]:\nmain.main()\n") == "unknown", "")

	// U7
	n, err := kbLine(" 1000 kB")
	maxrss := int64(1000) * 1024
	check("U7 units", err == nil && n == 1024000 && maxrss == n, "n=%d", n)

	// U6
	uid := os.Getuid()
	check("U6 0755", checkDirInfo(fakeFI{fs.ModeDir | 0o755, uint32(uid)}, uid) != nil, "")
	check("U6 symlink", checkDirInfo(fakeFI{fs.ModeSymlink | 0o700, uint32(uid)}, uid) != nil, "")
	check("U6 other owner", checkDirInfo(fakeFI{fs.ModeDir | 0o700, uint32(uid + 1)}, uid) != nil, "")
	check("U6 good", checkDirInfo(fakeFI{fs.ModeDir | 0o700, uint32(uid)}, uid) == nil, "")
	if err := secureDirs(ws, filepath.Join(ws, "selfcheck")); err != nil {
		return err
	}
	scDir := filepath.Join(ws, "selfcheck", fmt.Sprintf("run-%d", time.Now().UnixNano()))
	if _, err := underWS(scDir, "selfcheck"); err != nil {
		return err
	}
	err = secureDir(scDir)
	fi, _ := os.Lstat(scDir)
	check("U6 create", err == nil && fi != nil && fi.Mode().Perm() == 0o700, "err=%v", err)
	check("U6 outside ws", secureDir("/var/tmp/not-t33") != nil, "")
	defer os.RemoveAll(scDir)

	// U5
	link := filepath.Join(scDir, "link")
	if err := os.Symlink(testbedRoot, link); err != nil {
		return err
	}
	for _, c := range []struct{ p, sub string }{
		{testbedMeta, "testbed"}, {ws + "/../home", "testbed"}, {link + "/x", "selfcheck"},
		{ws + "/synthx/a", "synth"}, {ws + "/synth", "synth"}, {ws + "/saves/a", "../saves"},
	} {
		_, err := underWS(c.p, c.sub)
		check("U5 refuse", err != nil, "%s in %s", c.p, c.sub)
	}
	check("U5 bad name", checkName("../x") != nil, "")
	for _, c := range []struct{ p, sub string }{{ws + "/synth/tree", "synth"}, {ws + "/testbed/home.dcfh", "testbed"}, {ws + "/saves/tb", "saves"}} {
		_, err := underWS(c.p, c.sub)
		check("U5 accept", err == nil, "%s: %v", c.p, err)
	}

	if err := selfcheckBallast(scDir, check); err != nil {
		return err
	}
	if err := selfcheckSize(scDir, check); err != nil {
		return err
	}
	if fails > 0 {
		return fmt.Errorf("%d check(s) failed", fails)
	}
	fmt.Println("selfcheck: all passed")
	return nil
}

func selfMemStats() memStats {
	var r runtime.MemStats
	runtime.ReadMemStats(&r)
	return memStats{int64(r.HeapInuse), int64(r.HeapIdle), int64(r.HeapReleased), int64(r.StackInuse), int64(r.MSpanInuse),
		int64(r.MCacheInuse), int64(r.GCSys), int64(r.OtherSys), int64(r.BuckHashSys), int64(r.NumGC), int64(r.NextGC)}
}

// selfcheckBallast is TC-U4: known heap + mmap ballast must be attributed.
func selfcheckBallast(dir string, check func(string, bool, string, ...any)) error {
	heap := make([]byte, 256<<20)
	for i := 0; i < len(heap); i += 4096 {
		heap[i] = 1
	}
	fp := filepath.Join(dir, "ballast.idx")
	if err := os.WriteFile(fp, bytes.Repeat([]byte{7}, 128<<20), 0o600); err != nil {
		return err
	}
	f, err := os.Open(fp)
	if err != nil {
		return err
	}
	defer f.Close()
	mm, err := syscall.Mmap(int(f.Fd()), 0, 128<<20, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return err
	}
	defer syscall.Munmap(mm) //nolint:errcheck // process exits soon
	var sink byte
	for i := 0; i < len(mm); i += 4096 {
		sink += mm[i]
	}
	sb, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return err
	}
	ps, err := parseStatus(string(sb))
	if err != nil {
		return err
	}
	sf, err := os.Open("/proc/self/smaps")
	if err != nil {
		return err
	}
	c, _, err := parseSmaps(sf, dir)
	sf.Close()
	if err != nil {
		return err
	}
	ms := selfMemStats()
	a := ms.HeapInuse
	b := ms.HeapIdle - ms.HeapReleased
	d := ms.StackInuse + ms.MSpanInuse + ms.MCacheInuse + ms.GCSys + ms.OtherSys + ms.BuckHashSys + (ps.RssFile - c)
	gap := ps.VmRSS - a - b - c - d
	check("U4 (a) heap", a >= 256<<20, "a=%s", human(a))
	check("U4 (c) mmap", math.Abs(float64(c-128<<20)) <= 0.10*float64(128<<20), "c=%s (sink %d)", human(c), sink)
	check("U4 gap", math.Abs(float64(gap)) <= 0.10*float64(ps.VmRSS), "gap=%s vmrss=%s (b=%s d=%s)", human(gap), human(ps.VmRSS), human(b), human(d))
	runtime.KeepAlive(heap)
	_ = sink
	return nil
}

// selfcheckSize is TC-U8: size prediction against a real dcfh index.
func selfcheckSize(dir string, check func(string, bool, string, ...any)) error {
	rng := rand.New(rand.NewPCG(1, 2))
	h := pathHist{BucketWidth: 10, IndexBytes: headerSize}
	for i := 0; i < 1000; i++ {
		l := 20 + int(math.Abs(rng.NormFloat64()*40)) + rng.IntN(60)
		b := l / 10
		for len(h.Counts) <= b {
			h.Counts = append(h.Counts, 0)
		}
		h.Counts[b]++
		h.Total++
		h.MeanLen += float64(l) / 1000
		h.IndexBytes += entrySize(l)
	}
	hp := filepath.Join(dir, "pathhist.json")
	if err := writeJSON(hp, h); err != nil {
		return err
	}
	tree := filepath.Join(dir, "tree")
	if err := cmdGen([]string{"--entries", "1000", "--hist", hp, "--out", tree, "--ref-size", "0"}); err != nil {
		return err
	}
	env, _ := cleanEnv()
	for _, c := range []*exec.Cmd{exec.Command(dcfhBin, "init", tree), exec.Command(dcfhBin, "update")} {
		c.Dir, c.Env = tree, env
		if out, err := c.CombinedOutput(); err != nil {
			return fmt.Errorf("%v: %v: %s", c.Args, err, out)
		}
	}
	var gi genInfo
	if err := readJSON(filepath.Join(dir, "gen.json"), &gi); err != nil {
		return err
	}
	fi, err := os.Stat(filepath.Join(tree, ".dcfh", "main.idx"))
	if err != nil {
		return err
	}
	got := fi.Size()
	check("U8 exact prediction", math.Abs(float64(gi.PredictedSize-got)) <= 0.02*float64(got), "pred=%d real=%d", gi.PredictedSize, got)
	check("U8 hist estimate", math.Abs(float64(gi.HistEstimate-got)) <= 0.02*float64(got), "est=%d real=%d", gi.HistEstimate, got)
	return nil
}
