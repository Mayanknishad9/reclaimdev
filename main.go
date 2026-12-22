// Command reclaimdev finds and frees disk space eaten by dev caches, build folders and WSL/Docker disks.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/Mayanknishad9/reclaimdev/internal/dupes"
	"github.com/Mayanknishad9/reclaimdev/internal/targets"
	"github.com/Mayanknishad9/reclaimdev/internal/vhd"
	"github.com/Mayanknishad9/reclaimdev/internal/walk"
)

var version = "dev"

const usage = `reclaimdev: get back disk space from dev caches, build folders and WSL/Docker disks.

Usage:
  reclaimdev [scan] [--json] [--root DIR]... [--older-than 30d]
  reclaimdev clean TARGET... [--yes] [--dry-run] [--permanent] [--root DIR]... [--older-than 30d]
  reclaimdev compact (--distro NAME | --docker) [--yes] [--dry-run]
  reclaimdev version

scan is read-only and is the default. Targets for clean:
  %s
`

func main() {
	args := os.Args[1:]
	cmd := "scan"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "scan":
		err = runScan(args)
	case "clean":
		err = runClean(args)
	case "compact":
		err = runCompact(args)
	case "version":
		fmt.Println(version)
	case "help":
		fmt.Printf(usage, strings.Join(targets.GroupNames(), ", "))
	default:
		fmt.Fprintf(os.Stderr, usage, strings.Join(targets.GroupNames(), ", "))
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "reclaimdev:", err)
		os.Exit(1)
	}
}

func newFlags(name string) (*flag.FlagSet, *targets.Options) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	fs.Usage = func() { fmt.Fprintf(os.Stderr, usage, strings.Join(targets.GroupNames(), ", ")); fs.PrintDefaults() }
	o := &targets.Options{OlderThan: 30 * 24 * time.Hour}
	fs.Func("root", "project folder to search (repeatable; default: ~/source, ~/code, ~/projects, ~/dev, ~/Documents/GitHub, ~/oss)", func(s string) error {
		if s == "" {
			return fmt.Errorf("empty folder")
		}
		o.Roots = append(o.Roots, s)
		return nil
	})
	fs.Func("older-than", "only projects unchanged for this long, e.g. 30d or 12h (default 30d)", func(s string) (err error) {
		o.OlderThan, err = targets.ParseAge(s)
		return err
	})
	return fs, o
}

func runScan(args []string) error {
	fs, o := newFlags("scan")
	asJSON := fs.Bool("json", false, "print JSON instead of a table")
	fs.Parse(args)
	if len(o.Roots) == 0 {
		o.Roots = targets.DefaultRoots()
	}

	stop := progress()
	var items []targets.Item
	for _, d := range vhd.Find() {
		g := "wsl"
		if d.Docker {
			g = "docker"
		}
		items = append(items, targets.Item{Group: g, Kind: "vhd", Name: d.Name, Path: d.Path, Size: d.Size})
	}
	items = append(items, targets.Scan(*o, nil)...)
	var modelDirs []string
	for _, it := range items {
		if it.Kind == "model" {
			modelDirs = append(modelDirs, it.Path)
		}
	}
	for _, g := range dupes.Find(modelDirs, 500<<20) {
		items = append(items, targets.Item{Group: "duplicates", Kind: "dupe", Path: g.Paths[0], Size: g.Wasted(), Duplicates: g.Paths})
	}
	stop()
	targets.SortBySize(items)

	if *asJSON {
		e := json.NewEncoder(os.Stdout)
		e.SetIndent("", "  ")
		return e.Encode(items)
	}
	report(items, o)
	return nil
}

func report(items []targets.Item, o *targets.Options) {
	by := map[string][]targets.Item{}
	total := map[string]int64{}
	for _, it := range items {
		by[it.Kind] = append(by[it.Kind], it)
		total[it.Kind] += it.Size
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	row := func(cols ...string) { fmt.Fprintln(w, strings.Join(cols, "\t")+"\t") }
	head := func(title, kind string) {
		w.Flush()
		fmt.Printf("\n%s  %s\n", title, walk.FormatSize(total[kind]))
	}

	if xs := by["vhd"]; len(xs) > 0 {
		head("WSL / Docker disks", "vhd")
		for _, it := range xs {
			row("  "+it.Name, sz(it.Size), " "+short(it.Path))
		}
		w.Flush()
		fmt.Println("  Files deleted inside a distro stay allocated in its .vhdx. Compaction usually recovers the space deleted inside the distro:")
		fmt.Println("  reclaimdev compact --distro NAME   (or --docker)")
	}
	for _, s := range []struct{ title, kind string }{{"Caches", "cache"}, {"Models (not counted as reclaimable)", "model"}} {
		if xs := by[s.kind]; len(xs) > 0 {
			head(s.title, s.kind)
			for _, it := range xs {
				row("  "+it.Group, sz(it.Size), " "+short(it.Path))
			}
		}
	}
	if xs := by["project"]; len(xs) > 0 {
		head(fmt.Sprintf("Project folders untouched for %s", age(o.OlderThan)), "project")
		var order []string
		groups := map[string][]targets.Item{}
		sizes := map[string]int64{}
		for _, it := range xs {
			if groups[it.Group] == nil {
				order = append(order, it.Group)
			}
			groups[it.Group] = append(groups[it.Group], it)
			sizes[it.Group] += it.Size
		}
		for _, g := range order {
			row("  "+g, sz(sizes[g]), fmt.Sprintf(" %d folders, biggest:", len(groups[g])))
			for _, it := range groups[g][:min(5, len(groups[g]))] {
				row("", sz(it.Size), "   "+short(it.Path))
			}
		}
	}
	if xs := by["dupe"]; len(xs) > 0 {
		head("Duplicate model files (wasted)", "dupe")
		for _, it := range xs {
			for i, p := range it.Duplicates {
				size := ""
				if i == 0 {
					size = walk.FormatSize(it.Size)
				}
				row("", fmt.Sprintf("%9s", size), " "+short(p))
			}
		}
	}
	w.Flush()
	fmt.Printf("\nReclaimable: %s  (caches %s + projects %s + duplicate models %s)\n",
		walk.FormatSize(total["cache"]+total["project"]+total["dupe"]),
		walk.FormatSize(total["cache"]), walk.FormatSize(total["project"]), walk.FormatSize(total["dupe"]))
	fmt.Println("Free it with: reclaimdev clean all-caches node_modules ...   (shows the list and asks first)")
}

func runClean(args []string) error {
	fs, o := newFlags("clean")
	yes := fs.Bool("yes", false, "do not ask for confirmation")
	dry := fs.Bool("dry-run", false, "only show what would be removed")
	perm := fs.Bool("permanent", false, "delete instead of moving to the Recycle Bin (the bin does not free space until emptied)")
	names := parseAll(fs, args)
	if len(names) == 0 {
		return fmt.Errorf("say what to clean, e.g. `reclaimdev clean npm node_modules`; targets: %s", strings.Join(targets.GroupNames(), ", "))
	}
	groups, err := targets.Resolve(names)
	if err != nil {
		return err
	}
	if len(o.Roots) == 0 {
		o.Roots = targets.DefaultRoots()
	}
	stop := progress()
	items := targets.Scan(*o, groups)
	stop()
	targets.SortBySize(items)
	if len(items) == 0 {
		fmt.Println("Nothing to clean.")
		return nil
	}

	permanent := *perm || !targets.CanTrash
	var total int64
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, it := range items {
		total += it.Size
		fmt.Fprintf(w, "  %s\t%s\t %s\t %s\t\n", it.Group, sz(it.Size), short(it.Path), targets.Method(it, permanent))
	}
	w.Flush()
	fmt.Printf("Total: %s in %d folders\n", walk.FormatSize(total), len(items))
	if *dry {
		return nil
	}
	if !*yes {
		want := "yes"
		if permanent {
			want = walk.FormatSize(total)
			fmt.Printf("This deletes permanently. Type the total (%s) to continue: ", want)
		} else {
			fmt.Print("Type yes to continue: ")
		}
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if strings.TrimSpace(line) != want {
			return fmt.Errorf("cancelled, nothing removed")
		}
	}
	failed := 0
	for _, it := range items {
		if err := targets.Clean(it, permanent); err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "  failed %s: %v\n", short(it.Path), err)
			continue
		}
		fmt.Printf("  cleaned %s (%s)\n", short(it.Path), walk.FormatSize(it.Size))
	}
	if !permanent {
		fmt.Println("Items went to the Recycle Bin. Empty it to actually free the space.")
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d items failed", failed, len(items))
	}
	return nil
}

func runCompact(args []string) error {
	fs := flag.NewFlagSet("compact", flag.ExitOnError)
	distro := fs.String("distro", "", "WSL distro to compact, as listed by wsl -l")
	docker := fs.Bool("docker", false, "compact Docker Desktop's disk")
	yes := fs.Bool("yes", false, "do not ask for confirmation")
	dry := fs.Bool("dry-run", false, "only print the steps")
	fs.Parse(args)
	if fs.NArg() > 0 { // flags after it, such as --dry-run, were not parsed
		return fmt.Errorf("unexpected argument %q; quote a distro name that has spaces", fs.Arg(0))
	}
	if !vhd.Supported {
		fmt.Println("compact is not applicable here: it shrinks WSL/Docker Desktop .vhdx files on Windows. scan and clean work for caches.")
		return nil
	}
	all := vhd.Find()
	var sel []vhd.Disk
	for _, d := range all {
		if (*docker && d.Docker) || (*distro != "" && strings.EqualFold(d.Name, *distro)) {
			sel = append(sel, d)
		}
	}
	if len(sel) == 0 {
		fmt.Println("Pick a disk with --distro NAME or --docker. Found:")
		for _, d := range all {
			fmt.Printf("  %-24s %9s  %s\n", d.Name, walk.FormatSize(d.Size), short(d.Path))
		}
		return fmt.Errorf("no disk selected")
	}

	optimize := vhd.HasOptimizeVHD()
	fmt.Println("This will stop all WSL distros and Docker Desktop's engine, then run:")
	for _, s := range vhd.Steps(sel, optimize) {
		fmt.Println("  " + s)
	}
	for _, d := range sel {
		if !d.Docker {
			fmt.Printf("Tip: WSL 3.0 and later can do this itself: wsl --manage %s --compact\n", d.Name)
		}
	}
	if *dry {
		return nil
	}
	if !vhd.IsAdmin() {
		return fmt.Errorf("compact needs an elevated (Run as administrator) terminal")
	}
	if !*yes {
		fmt.Print("Save your work in WSL and quit Docker Desktop. Type yes to continue: ")
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if strings.TrimSpace(line) != "yes" {
			return fmt.Errorf("cancelled")
		}
	}
	if err := vhd.Compact(sel, optimize, os.Stdout); err != nil {
		return err
	}
	for _, d := range sel {
		after := d.Size
		if fi, err := os.Stat(d.Path); err == nil {
			after = fi.Size()
		}
		fmt.Printf("  %s: %s -> %s (freed %s)\n", d.Name, walk.FormatSize(d.Size), walk.FormatSize(after), walk.FormatSize(d.Size-after))
	}
	return nil
}

// parseAll parses flags placed anywhere and returns the positional args.
func parseAll(fs *flag.FlagSet, args []string) []string {
	var pos []string
	for fs.Parse(args); fs.NArg() > 0; fs.Parse(args) {
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}
	return pos
}

// progress prints a live file count to stderr when it is a terminal.
func progress() func() {
	if fi, err := os.Stderr.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return func() {}
	}
	done, finished := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		t := time.NewTicker(150 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-done:
				fmt.Fprintf(os.Stderr, "\r%40s\r", "")
				return
			case <-t.C:
				fmt.Fprintf(os.Stderr, "\rscanning... %d files", walk.Files.Load())
			}
		}
	}()
	return func() { close(done); <-finished }
}

func short(p string) string {
	if h, _ := os.UserHomeDir(); h != "" && len(p) > len(h) && strings.EqualFold(p[:len(h)], h) && os.IsPathSeparator(p[len(h)]) {
		return "~" + p[len(h):]
	}
	return p
}

func age(d time.Duration) string {
	if d%(24*time.Hour) == 0 {
		return fmt.Sprintf("%dd+", d/(24*time.Hour))
	}
	return d.String() + "+"
}

func sz(n int64) string { return fmt.Sprintf("%9s", walk.FormatSize(n)) }
