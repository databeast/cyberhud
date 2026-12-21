// Package collector implements the core logic for the image collector tool.
// It walks source mode directories, finds PNG and GIF snapshots (and gallery
// fragments), and copies them into the documentation source tree.
package collector

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Summary reports what the collector did.
type Summary struct {
	ModesProcessed int
	ModesSkipped   int
	FilesCopied    int
}

// CollectAll walks srcRoot for mode subdirectories, copies the .png, .gif and
// .md files from each <mode>/snapshots/ into dstRoot/<mode>/.
// Returns a summary of modes processed and files copied.
func CollectAll(srcRoot, dstRoot string) (Summary, error) {
	var s Summary

	// Read immediate subdirectories of srcRoot (these are mode dirs).
	entries, err := os.ReadDir(srcRoot)
	if err != nil {
		return s, fmt.Errorf("reading source root %q: %w", srcRoot, err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		mode := entry.Name()
		snapshotDir := filepath.Join(srcRoot, mode, "snapshots")

		// Check if snapshots/ exists for this mode.
		info, err := os.Stat(snapshotDir)
		if err != nil {
			if os.IsNotExist(err) {
				// A mode with no snapshot directory is skipped without error.
				s.ModesSkipped++
				continue
			}
			return s, fmt.Errorf("checking snapshot dir for mode %q: %w", mode, err)
		}
		if !info.IsDir() {
			s.ModesSkipped++
			continue
		}

		// List the files to copy (.png, .gif, .md).
		pngFiles, err := listPNGFiles(snapshotDir)
		if err != nil {
			return s, fmt.Errorf("listing snapshots for mode %q: %w", mode, err)
		}

		// If there is nothing to copy, skip without error.
		if len(pngFiles) == 0 {
			s.ModesSkipped++
			continue
		}

		// Mode has files to copy — process it.
		dstDir := filepath.Join(dstRoot, mode)

		// Clean the destination dir before copying (remove stale files).
		if err := os.RemoveAll(dstDir); err != nil {
			return s, fmt.Errorf("cleaning destination dir %q: %w", dstDir, err)
		}

		// Create the destination directory (including intermediates).
		if err := os.MkdirAll(dstDir, 0o755); err != nil {
			return s, fmt.Errorf("creating destination dir %q: %w", dstDir, err)
		}

		// Copy each file byte-for-byte.
		for _, name := range pngFiles {
			srcPath := filepath.Join(snapshotDir, name)
			dstPath := filepath.Join(dstDir, name)
			if err := copyFile(srcPath, dstPath); err != nil {
				return s, fmt.Errorf("copying %q to %q: %w", srcPath, dstPath, err)
			}
			s.FilesCopied++
		}

		s.ModesProcessed++
	}

	return s, nil
}

// listPNGFiles returns the filenames in dir the collector copies: the exact
// lowercase ".png", ".gif" and ".md" extensions.
func listPNGFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var pngs []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := filepath.Ext(e.Name())
		// Only the exact lowercase ".png" extension,
		// plus ".md" for gallery fragment files and ".gif" animations
		// (the gallery tool puts the largest one at the top of each page).
		if ext == ".png" || ext == ".md" || ext == ".gif" {
			pngs = append(pngs, e.Name())
		}
	}
	return pngs, nil
}

// copyFile copies src to dst byte-for-byte, preserving content exactly.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}

	return out.Close()
}
