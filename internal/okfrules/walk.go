package okfrules

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// WalkMarkdownFiles walks root and returns the slash-separated paths (relative
// to root) of every .md file discovered, sorted lexically for determinism.
// Hidden dot-directories and dot-files (e.g. .git, .github, .claude, .obsidian,
// .hidden.md; OKF v0.3 §3.2 rule 4, issue #252) and symlinks resolving outside
// root (OKF v0.3 §3.2 rule 5, §6) are skipped.
func WalkMarkdownFiles(root string) ([]string, error) {
	files, _, err := WalkMarkdownFilesChecked(root)
	return files, err
}

// WalkMarkdownFilesChecked is WalkMarkdownFiles plus the sorted list of
// bundle-relative symlink paths that were skipped because they resolved outside
// root (or could not be resolved), allowing validators to emit advisories.
func WalkMarkdownFilesChecked(root string) (files []string, skippedSymlinks []string, err error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, nil, err
	}
	if evalRoot, serr := filepath.EvalSymlinks(absRoot); serr == nil {
		absRoot = evalRoot
	}

	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		// Spec §3.2 rule 4: files and directories starting with '.' are not part of the bundle.
		if p != root && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		// Spec §3.2 rule 5 & §6: do not follow symlinks escaping the bundle root.
		if d.Type()&os.ModeSymlink != 0 {
			rel, rerr := filepath.Rel(root, p)
			if rerr != nil {
				rel = p
			}
			target, serr := filepath.EvalSymlinks(p)
			if serr != nil || !isWithinRoot(absRoot, target) {
				skippedSymlinks = append(skippedSymlinks, filepath.ToSlash(rel))
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(d.Name()), ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	sort.Strings(skippedSymlinks)
	return files, skippedSymlinks, nil
}

func isWithinRoot(absRoot, target string) bool {
	rel, err := filepath.Rel(absRoot, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
