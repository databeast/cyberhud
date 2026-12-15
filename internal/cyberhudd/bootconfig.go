package cyberhudd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Raspberry Pi boot configuration (config.txt) support for panels that need
// firmware settings, such as a device-tree overlay, before the kernel can
// drive them. The package installer uses it through cyberhudd's -boot-config
// flags, so the knowledge of which panel needs what stays in the panel
// registry.

// bootConfigPaths are where Raspberry Pi OS keeps config.txt, newest first.
var bootConfigPaths = []string{"/boot/firmware/config.txt", "/boot/config.txt"}

// findBootConfig returns the first config.txt that exists.
func findBootConfig() (string, error) {
	for _, p := range bootConfigPaths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no Raspberry Pi boot configuration found (looked for %s)", strings.Join(bootConfigPaths, ", "))
}

// missingBootLines returns the lines of want that content does not already
// apply to every board. A line counts as present only where it applies to
// every board: before the first section header, or under an [all] section. A
// dtoverlay line counts as present if the same overlay is loaded with any
// parameters, so settings the user added (rotate=90, say) are kept.
func missingBootLines(content string, want []string) []string {
	var active []string
	applies := true
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			applies = strings.EqualFold(line, "[all]")
			continue
		}
		if applies {
			active = append(active, line)
		}
	}

	var missing []string
	for _, w := range want {
		found := false
		for _, a := range active {
			if sameBootSetting(a, w) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, w)
		}
	}
	return missing
}

// sameBootSetting reports whether two config.txt lines set the same thing.
func sameBootSetting(have, want string) bool {
	const overlay = "dtoverlay="
	if strings.HasPrefix(want, overlay) && strings.HasPrefix(have, overlay) {
		name := func(s string) string {
			n, _, _ := strings.Cut(strings.TrimPrefix(s, overlay), ",")
			return strings.TrimSpace(n)
		}
		return name(have) == name(want)
	}
	return have == want
}

// applyBootConfig adds the missing lines of want to the config.txt at path,
// under an [all] section at the end of the file, and returns the lines it
// added. Before changing the file it saves a timestamped copy next to it. A
// file that already has every line is left untouched.
func applyBootConfig(path, panel string, want []string, now time.Time) (added []string, backup string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	added = missingBootLines(string(data), want)
	if len(added) == 0 {
		return nil, "", nil
	}

	backup = fmt.Sprintf("%s.cyberhud-%s.bak", path, now.Format("20060102-150405"))
	if err := os.WriteFile(backup, data, 0o644); err != nil {
		return nil, "", fmt.Errorf("save backup %s: %w", backup, err)
	}

	var b strings.Builder
	b.Write(data)
	if len(data) > 0 && data[len(data)-1] != '\n' {
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "\n# Added by cyberhud for the %s display panel.\n[all]\n", panel)
	for _, l := range added {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	if err := writeFileAtomic(path, []byte(b.String())); err != nil {
		return nil, backup, err
	}
	return added, backup, nil
}

// writeFileAtomic replaces path with data through a temporary file in the
// same directory, so a power cut leaves either the old file or the new one.
func writeFileAtomic(path string, data []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cyberhud-config-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	fail := func(err error) error {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return fail(err)
	}
	if err := tmp.Sync(); err != nil {
		return fail(err)
	}
	if err := tmp.Close(); err != nil {
		return fail(err)
	}
	_ = os.Chmod(name, info.Mode().Perm())
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

// runBootConfig implements the -boot-config flags. Without apply it prints
// the lines the panel still needs, one per line, and nothing when it needs
// none. With apply it adds them and reports what it changed on out.
func runBootConfig(out io.Writer, panel string, want []string, file string, apply bool) error {
	if len(want) == 0 {
		return nil
	}
	if file == "" {
		var err error
		if file, err = findBootConfig(); err != nil {
			if !apply {
				// Nothing to compare against: every line is still needed.
				for _, l := range want {
					fmt.Fprintln(out, l)
				}
				return nil
			}
			return err
		}
	}
	if !apply {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		for _, l := range missingBootLines(string(data), want) {
			fmt.Fprintln(out, l)
		}
		return nil
	}

	added, backup, err := applyBootConfig(file, panel, want, time.Now())
	if err != nil {
		return err
	}
	if len(added) == 0 {
		fmt.Fprintf(out, "cyberhud: %s already has the boot settings the %s panel needs\n", file, panel)
		return nil
	}
	for _, l := range added {
		fmt.Fprintf(out, "cyberhud: added %q to %s for the %s panel\n", l, file, panel)
	}
	fmt.Fprintf(out, "cyberhud: the previous %s is saved as %s\n", filepath.Base(file), backup)
	fmt.Fprintf(out, "cyberhud: reboot for the %s panel to work\n", panel)
	return nil
}
