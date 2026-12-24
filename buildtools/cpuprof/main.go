// Command cpuprof collects CPU profiles from a running cyberhudd over a long
// window. It pulls back-to-back pprof CPU profiles from the daemon's -pprof
// address and records the daemon's CPU use for each slice from /proc, so the
// profiles can be merged into one flame graph and compared with the average
// CPU figure. Run it on the machine the daemon runs on (Linux only).
//
// The daemon must be started with -pprof, for example
// DAEMON_FLAGS=-pprof=127.0.0.1:6060. `make profile-cpu` runs this tool and
// merges the slices; `make profile-flame` serves the flame graph.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// clockTicksPerSecond is the kernel's USER_HZ, which /proc/<pid>/stat reports
// CPU time in. It is 100 on every Linux the daemon runs on.
const clockTicksPerSecond = 100

func main() {
	addr := flag.String("addr", "127.0.0.1:6060", "the daemon's -pprof address")
	proc := flag.String("process", "cyberhudd", "name of the daemon process, for CPU accounting")
	total := flag.Duration("duration", time.Hour, "total collection time")
	slice := flag.Duration("slice", 30*time.Second, "length of each CPU profile")
	out := flag.String("out", "", "directory to write slices and cpu.csv into (required)")
	flag.Parse()
	if *out == "" || *slice <= 0 || *total < *slice {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*addr, *proc, *out, *total, *slice); err != nil {
		log.Fatalf("cpuprof: %v", err)
	}
}

func run(addr, proc, out string, total, slice time.Duration) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	csv, err := os.Create(filepath.Join(out, "cpu.csv"))
	if err != nil {
		return err
	}
	defer csv.Close()
	fmt.Fprintln(csv, "start,seconds,cpu_percent_of_one_core")

	// Ctrl-C ends collection early. The slice in flight is discarded, and the
	// finished ones are kept.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	url := fmt.Sprintf("http://%s/debug/pprof/profile?seconds=%d", addr, int(slice.Seconds()))
	deadline := time.Now().Add(total)
	var cpuSum, wallSum float64
	for i := 0; ctx.Err() == nil && time.Now().Add(slice).Before(deadline.Add(time.Second)); i++ {
		pid, err := findPID(proc)
		if err != nil {
			return err
		}
		before, err := cpuSeconds(pid)
		if err != nil {
			return err
		}
		start := time.Now()
		path := filepath.Join(out, fmt.Sprintf("slice-%05d.pb.gz", i))
		if err := fetch(ctx, url, path, slice+30*time.Second); err != nil {
			os.Remove(path)
			if ctx.Err() != nil {
				break
			}
			return err
		}
		wall := time.Since(start).Seconds()
		after, err := cpuSeconds(pid)
		if err != nil {
			return err
		}
		used := after - before
		cpuSum += used
		wallSum += wall
		fmt.Fprintf(csv, "%s,%.1f,%.2f\n", start.Format(time.RFC3339), wall, 100*used/wall)
		log.Printf("slice %d: %.2f%% of one core", i, 100*used/wall)
	}
	if wallSum == 0 {
		return fmt.Errorf("no slices collected")
	}
	log.Printf("average over %.0fs: %.2f%% of one core", wallSum, 100*cpuSum/wallSum)
	return nil
}

// fetch downloads url into path.
func fetch(ctx context.Context, url, path string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("%s: %s: %s", url, resp.Status, strings.TrimSpace(string(body)))
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// findPID returns the PID of the process whose /proc comm is name.
func findPID(name string) (int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, err
	}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		comm, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
		if err == nil && strings.TrimSpace(string(comm)) == name {
			return pid, nil
		}
	}
	return 0, fmt.Errorf("no running process named %q", name)
}

// cpuSeconds returns the user plus system CPU time the process has used.
func cpuSeconds(pid int) (float64, error) {
	b, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return 0, err
	}
	// The command name in field 2 is parenthesised and may hold spaces, so
	// count fields from the closing parenthesis. utime and stime are fields
	// 14 and 15 overall, which are indexes 11 and 12 after the state field.
	s := string(b)
	end := strings.LastIndexByte(s, ')')
	if end < 0 {
		return 0, fmt.Errorf("unparseable /proc/%d/stat", pid)
	}
	fields := strings.Fields(s[end+1:])
	if len(fields) < 13 {
		return 0, fmt.Errorf("short /proc/%d/stat", pid)
	}
	utime, err := strconv.ParseUint(fields[11], 10, 64)
	if err != nil {
		return 0, err
	}
	stime, err := strconv.ParseUint(fields[12], 10, 64)
	if err != nil {
		return 0, err
	}
	return float64(utime+stime) / clockTicksPerSecond, nil
}
