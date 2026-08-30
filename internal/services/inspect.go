package services

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const topFilesLimit = 10

var bundleIDRe = regexp.MustCompile(`^[0-9a-fA-F]{48}$`)

// InspectOpts controls zbackup inspect deep invocation.
type InspectOpts struct {
	NonEncrypted bool
	PasswordFile string
}

// FileBundleSize is one backup file ranked by listed-bundle disk size.
type FileBundleSize struct {
	Path      string `json:"path"`
	SizeBytes int64  `json:"size_bytes"`
}

// InventoryReport is the backup-tree inspect result.
type InventoryReport struct {
	TotalBackups         int              `json:"total_backups"`
	TotalChunks          int              `json:"total_chunks"`
	TotalChunksDataBytes int64            `json:"total_chunks_data_bytes"`
	TopFiles             []FileBundleSize `json:"top_files"`
}

type inspectRunner func(zbackupPath, backupFile string, opts InspectOpts) (string, error)

// TreeInspector walks a backups directory and aggregates listed bundle files.
type TreeInspector struct {
	runInspect inspectRunner
	warn       io.Writer
}

// NewTreeInspector creates an inspector that shells out to zbackup.
func NewTreeInspector() *TreeInspector {
	return &TreeInspector{
		runInspect: defaultRunInspect,
		warn:       os.Stderr,
	}
}

// DetectRepoRoot walks up from start until a directory contains both bundles/ and index/.
func DetectRepoRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		dir = filepath.Dir(dir)
	}

	for {
		if isDir(filepath.Join(dir, "bundles")) && isDir(filepath.Join(dir, "index")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not auto-detect zbackup repository root directory")
		}
		dir = parent
	}
}

// ParseBundleIDs extracts 48-hex bundle IDs after "Bundles containing backup chunks:".
func ParseBundleIDs(output string) []string {
	var ids []string
	inBundles := false
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "DEBUG") || strings.Contains(line, "Loading index file") {
			continue
		}
		if strings.Contains(line, "Bundles containing backup chunks:") {
			inBundles = true
			continue
		}
		if !inBundles {
			continue
		}
		id := strings.TrimSpace(line)
		if bundleIDRe.MatchString(id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// InspectTree walks backupsDir for .zbk files, runs zbackup inspect deep on each,
// and reports distinct listed bundle files plus a top-10 by per-file size.
func (i *TreeInspector) InspectTree(backupsDir, repoPath, zbackupPath string, opts InspectOpts) (*InventoryReport, error) {
	backupsDir, err := filepath.Abs(backupsDir)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(backupsDir)
	if err != nil {
		return nil, fmt.Errorf("backups directory: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("backups path is not a directory: %s", backupsDir)
	}

	if repoPath == "" {
		repoPath, err = DetectRepoRoot(backupsDir)
		if err != nil {
			return nil, err
		}
	} else {
		repoPath, err = filepath.Abs(repoPath)
		if err != nil {
			return nil, err
		}
	}

	if zbackupPath == "" {
		zbackupPath = "zbackup"
	}

	warn := i.warn
	if warn == nil {
		warn = io.Discard
	}
	run := i.runInspect
	if run == nil {
		run = defaultRunInspect
	}

	type fileStat struct {
		rel  string
		size int64
	}

	var files []fileStat
	union := make(map[string]struct{})

	err = filepath.Walk(backupsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if filepath.Ext(info.Name()) != ".zbk" {
			return nil
		}

		output, err := run(zbackupPath, path, opts)
		if err != nil {
			return fmt.Errorf("inspect deep failed for %s: %w", path, err)
		}

		ids := uniqueIDs(ParseBundleIDs(output))
		var fileBytes int64
		for _, id := range ids {
			union[id] = struct{}{}
			sz, missing := bundleFileSize(repoPath, id)
			if missing {
				fmt.Fprintf(warn, "WARNING: Missing bundle file: %s\n", bundlePath(repoPath, id))
				continue
			}
			fileBytes += sz
		}

		rel, err := filepath.Rel(backupsDir, path)
		if err != nil {
			rel = path
		}
		files = append(files, fileStat{rel: rel, size: fileBytes})
		return nil
	})
	if err != nil {
		return nil, err
	}

	var totalBytes int64
	for id := range union {
		sz, missing := bundleFileSize(repoPath, id)
		if missing {
			continue
		}
		totalBytes += sz
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].size == files[j].size {
			return files[i].rel < files[j].rel
		}
		return files[i].size > files[j].size
	})

	limit := topFilesLimit
	if len(files) < limit {
		limit = len(files)
	}
	top := make([]FileBundleSize, 0, limit)
	for n := 0; n < limit; n++ {
		top = append(top, FileBundleSize{Path: files[n].rel, SizeBytes: files[n].size})
	}

	return &InventoryReport{
		TotalBackups:         len(files),
		TotalChunks:          len(union),
		TotalChunksDataBytes: totalBytes,
		TopFiles:             top,
	}, nil
}

func defaultRunInspect(zbackupPath, backupFile string, opts InspectOpts) (string, error) {
	args := []string{"inspect", "deep"}
	if opts.PasswordFile != "" {
		args = append(args, "--password-file", opts.PasswordFile)
	} else if opts.NonEncrypted {
		args = append(args, "--non-encrypted")
	}
	args = append(args, backupFile)

	cmd := exec.Command(zbackupPath, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%w\n%s", err, string(out))
	}
	return string(out), nil
}

func uniqueIDs(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func bundlePath(repoPath, id string) string {
	prefix := id
	if len(id) >= 2 {
		prefix = id[:2]
	}
	return filepath.Join(repoPath, "bundles", prefix, id)
}

func bundleFileSize(repoPath, id string) (int64, bool) {
	path := bundlePath(repoPath, id)
	info, err := os.Stat(path)
	if err != nil {
		return 0, true
	}
	return info.Size(), false
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
