package services

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleInspectOutput = `DEBUG: something
Loading index file /repo/index/abc
Loading index...
Index loaded.
Using up to 40 MB of RAM as cache
Backup file: backups/home/firefox-2026-08-29.tar.zbk
Restore iterations: 2
Original size: 1212405760
Duration (seconds): 7
SHA256 sum of data: 9d9c0cbaf4b66e7982435988c4173a48ec7802c61fcbf196bfd7bace79996f21
Bundles containing backup chunks:
0c560545e27a82e56e2f4daec9207233705133445fc9bec8
5d174dd150a342564dff85404dcc27901a8fa083aa3e37c7
`

const (
	bundleA = "0c560545e27a82e56e2f4daec9207233705133445fc9bec8"
	bundleB = "5d174dd150a342564dff85404dcc27901a8fa083aa3e37c7"
	bundleC = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

func TestParseBundleIDs_RealSample(t *testing.T) {
	ids := ParseBundleIDs(sampleInspectOutput)
	assert.Equal(t, []string{bundleA, bundleB}, ids)
}

func TestDetectRepoRoot(t *testing.T) {
	repoDir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(repoDir, "bundles"), 0755))
	require.NoError(t, os.MkdirAll(filepath.Join(repoDir, "index"), 0755))
	backupsDir := filepath.Join(repoDir, "backups", "home")
	require.NoError(t, os.MkdirAll(backupsDir, 0755))

	root, err := DetectRepoRoot(backupsDir)
	require.NoError(t, err)
	assert.Equal(t, repoDir, root)

	_, err = DetectRepoRoot(t.TempDir())
	assert.Error(t, err)
}

func TestInspectTree_BundleUnionVsPerFile(t *testing.T) {
	repoDir := t.TempDir()
	backupsDir := filepath.Join(repoDir, "backups")
	require.NoError(t, os.MkdirAll(filepath.Join(repoDir, "index"), 0755))
	require.NoError(t, os.MkdirAll(filepath.Join(backupsDir, "nested"), 0755))

	writeBundle(t, repoDir, bundleA, 100)
	writeBundle(t, repoDir, bundleB, 40)
	writeBundle(t, repoDir, bundleC, 25)

	require.NoError(t, os.WriteFile(filepath.Join(backupsDir, "nested", "file1.zbk"), []byte("a"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(backupsDir, "file2.zbk"), []byte("b"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(backupsDir, "file3.zbk"), []byte("c"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(backupsDir, "ignored.txt"), []byte("no"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(backupsDir, "file2.zbk.meta"), []byte("{}"), 0644))

	mock := filepath.Join(repoDir, "mock_zbackup.sh")
	script := `#!/bin/sh
file=""
for a in "$@"; do file="$a"; done
base=$(basename "$file")
case "$base" in
  file1.zbk)
    printf '%s\n' "DEBUG: skip" "Loading index file x" "Bundles containing backup chunks:" \
      "0c560545e27a82e56e2f4daec9207233705133445fc9bec8" \
      "5d174dd150a342564dff85404dcc27901a8fa083aa3e37c7"
    ;;
  file2.zbk)
    printf '%s\n' "Bundles containing backup chunks:" \
      "0c560545e27a82e56e2f4daec9207233705133445fc9bec8"
    ;;
  file3.zbk)
    printf '%s\n' "Bundles containing backup chunks:" \
      "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    ;;
  *)
    echo "unexpected $file" >&2
    exit 1
    ;;
esac
`
	require.NoError(t, os.WriteFile(mock, []byte(script), 0755))

	var warn bytes.Buffer
	inspector := &TreeInspector{
		runInspect: defaultRunInspect,
		warn:       &warn,
	}

	report, err := inspector.InspectTree(backupsDir, repoDir, mock, InspectOpts{NonEncrypted: true})
	require.NoError(t, err)

	// Union of A, B, C = 165; file1 lists A+B = 140; file2 lists A = 100; file3 lists C = 25
	assert.Equal(t, 3, report.TotalBackups)
	assert.Equal(t, 3, report.TotalChunks)
	assert.Equal(t, int64(165), report.TotalChunksDataBytes)
	require.Len(t, report.TopFiles, 3)
	assert.Equal(t, "nested/file1.zbk", report.TopFiles[0].Path)
	assert.Equal(t, int64(140), report.TopFiles[0].SizeBytes)
	assert.Equal(t, "file2.zbk", report.TopFiles[1].Path)
	assert.Equal(t, int64(100), report.TopFiles[1].SizeBytes)
	assert.Equal(t, "file3.zbk", report.TopFiles[2].Path)
	assert.Equal(t, int64(25), report.TopFiles[2].SizeBytes)
}

func TestInspectTree_MissingBundleWarns(t *testing.T) {
	repoDir := t.TempDir()
	backupsDir := filepath.Join(repoDir, "backups")
	require.NoError(t, os.MkdirAll(filepath.Join(repoDir, "bundles"), 0755))
	require.NoError(t, os.MkdirAll(filepath.Join(repoDir, "index"), 0755))
	require.NoError(t, os.MkdirAll(backupsDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(backupsDir, "only.zbk"), []byte("x"), 0644))

	writeBundle(t, repoDir, bundleA, 10)

	mock := filepath.Join(repoDir, "mock_zbackup.sh")
	script := `#!/bin/sh
printf '%s\n' "Bundles containing backup chunks:" \
  "0c560545e27a82e56e2f4daec9207233705133445fc9bec8" \
  "5d174dd150a342564dff85404dcc27901a8fa083aa3e37c7"
`
	require.NoError(t, os.WriteFile(mock, []byte(script), 0755))

	var warn bytes.Buffer
	inspector := &TreeInspector{warn: &warn}
	report, err := inspector.InspectTree(backupsDir, repoDir, mock, InspectOpts{})
	require.NoError(t, err)

	assert.Equal(t, 1, report.TotalBackups)
	assert.Equal(t, 2, report.TotalChunks)
	assert.Equal(t, int64(10), report.TotalChunksDataBytes)
	assert.Equal(t, int64(10), report.TopFiles[0].SizeBytes)
	assert.Contains(t, warn.String(), "Missing bundle file")
}

func writeBundle(t *testing.T, repoPath, id string, size int) {
	t.Helper()
	dir := filepath.Join(repoPath, "bundles", id[:2])
	require.NoError(t, os.MkdirAll(dir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, id), bytes.Repeat([]byte("x"), size), 0644))
}
