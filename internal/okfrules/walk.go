package okfrules

import (
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
)

// WalkMarkdownFiles walks root and returns the slash-separated paths (relative
// to root) of every .md file discovered, sorted lexically for determinism.
// Hidden dot-directories and dot-files (e.g. .git, .github, .claude, .obsidian,
// .hidden.md; OKF v0.3 §3.2 rule 4, issue #252) and symlinks resolving outside
// root (OKF v0.3 §3.2 rule 5, §6) are skipped using descriptor-confined os.Root.
func WalkMarkdownFiles(root string) ([]string, error) {
	files, _, err := WalkMarkdownFilesChecked(root)
	return files, err
}

// WalkMarkdownFilesChecked is WalkMarkdownFiles plus the sorted list of
// bundle-relative symlink paths that were skipped because they resolved outside
// root (or could not be resolved), allowing validators to emit advisories.
func WalkMarkdownFilesChecked(root string) (files []string, skippedSymlinks []string, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()
	return WalkMarkdownFilesInRoot(r)
}

// WalkMarkdownFilesInRoot walks an already-opened descriptor-confined *os.Root
// and returns the sorted slash-separated bundle-relative paths of all .md files
// plus any skipped symlinks that escaped or could not resolve inside r.
func WalkMarkdownFilesInRoot(r *os.Root) (files []string, skippedSymlinks []string, err error) {
	err = fs.WalkDir(r.FS(), ".", func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		// Spec §3.2 rule 4: files and directories starting with '.' are not part of the bundle.
		if p != "." && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		// Spec §3.2 rule 5 & §6: do not follow symlinks escaping the bundle root.
		// r.Stat enforces kernel/fd confinement via os.Root, rejecting any target
		// that escapes the root directory or is dangling.
		if d.Type()&fs.ModeSymlink != 0 {
			info, serr := r.Stat(p)
			if serr != nil {
				skippedSymlinks = append(skippedSymlinks, p)
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if info.IsDir() {
				return nil
			}
		}
		if d.IsDir() || !strings.EqualFold(path.Ext(d.Name()), ".md") {
			return nil
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	sort.Strings(skippedSymlinks)
	return files, skippedSymlinks, nil
}
