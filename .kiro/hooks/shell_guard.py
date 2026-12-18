#!/usr/bin/env python3
"""PreToolUse guard for the shell tools.

Blocks (exit 2, reason on stderr) shell calls that break the workspace shell
rule or the known shell-session pitfalls:

- background processes (control_bash_process start): they queue in the same
  session and lose output;
- compound or redirected commands: pipes, &&, ;, backticks, $( ), redirects,
  xargs, cd;
- sleep (polling a queued shell only lengthens the queue);
- multi-line perl rewrites (perl -0): edit files with the edit tools;
- a go build/test/vet while another go build/test/vet is still running.
"""
import json
import re
import subprocess
import sys


def find(obj, key):
    """First value for key anywhere in the hook payload."""
    if isinstance(obj, dict):
        if key in obj:
            return obj[key]
        for v in obj.values():
            r = find(v, key)
            if r is not None:
                return r
    elif isinstance(obj, list):
        for v in obj:
            r = find(v, key)
            if r is not None:
                return r
    return None


def block(reason):
    sys.stderr.write("shell-guard: " + reason + "\n")
    sys.exit(2)


try:
    payload = json.load(sys.stdin)
except Exception:
    sys.exit(0)

if find(payload, "action") == "start":
    block("no background processes: run one plain command with execute_bash and wait for it")

cmd = find(payload, "command")
if not isinstance(cmd, str) or not cmd.strip():
    sys.exit(0)

forbidden = [
    (r"\|", "no pipes"),
    (r"&&", "no &&"),
    (r";", "no ; (one command per call)"),
    (r"`|\$\(", "no command substitution"),
    (r"[<>]", "no redirects"),
    (r"\bxargs\b", "no xargs"),
    (r"(^|\s)cd\s", "no cd: set cwd instead"),
    (r"\bsleep\b", "no sleep: do not poll the shell"),
    (r"\bperl\s+-0", "no multi-line perl rewrites: use the edit tools"),
]
for pattern, reason in forbidden:
    if re.search(pattern, cmd):
        block(reason + ": " + cmd)

if re.search(r"\bgo\s+(test|vet|build)\b", cmd):
    try:
        running = subprocess.run(
            ["pgrep", "-f", r"go (test|vet|build)"],
            capture_output=True, text=True, timeout=5,
        ).stdout.split()
    except Exception:
        running = []
    if running:
        block("a go build/test/vet is already running (pids " + " ".join(running) + "): wait for it to finish")

sys.exit(0)
