package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The montage's wording: a dialect of code for the editor windows to type, the
// file names on their title bars, and the line that ends it. File names fit 12
// glyphs; the closing line 16.
type codeDialect struct {
	line   string    // the line left on screen when everything stops
	panes  [6]string // one title per window
	tokens []string  // what the windows type, a few at a time
}

var dialectPool = []codeDialect{
	{"I'M IN.", [6]string{"exploit.c", "shadow.db", "kernel.asm", "net.py", "vault.rs", "payload.sh"}, []string{
		"int", "0x7F", "for", "if(root)", "exec(", "sudo", "sock", "0xDEAD", "while(1)", "mov", "xor", "eax,", "ebx",
		"-->", "&&", "||", "ptr", "buf[0]", "fork();", "chmod", "+x", "key", "hash", "ssh", "ret;", "NULL", "cmp", "jmp",
		"0xFF", "/dev/mem", "kill -9", "token", "pkt", "recv(", "send(", "}", "{", "=>", "0b1011", "cat", "grep", "curl",
	}},
	{"GOT ROOT.", [6]string{"privesc.c", "suid.sh", "passwd.bak", "sudoers", "cron.d", "rootkit.ko"}, []string{
		"uid=0", "setuid(0)", "chown", "root:", "/etc/shadow", "sudo -s", "su -", "chmod 4755", "execve(", "/bin/sh",
		"ptrace(", "mmap(", "NOPASSWD", "wheel", "LD_PRELOAD", "insmod", "dmesg", "ls -la", "id", "whoami", "#!/bin/sh",
	}},
	{"IT'S OPEN.", [6]string{"firewall.cfg", "rules.v4", "nat.conf", "acl.txt", "vpn.ovpn", "ports.lst"}, []string{
		"ACCEPT", "DROP", "-A INPUT", "-p tcp", "--dport", "22", "443", "0.0.0.0/0", "ALLOW", "DENY", "any", "iptables",
		"nft add", "flush", "route", "gateway", "NAT", "SNAT", "MASQ", "ping", "traceroute", "open", "listen",
	}},
	{"DOWNLOADING.", [6]string{"dump.sql", "users.csv", "export.py", "backup.tar", "cards.db", "logs.json"}, []string{
		"SELECT", "FROM", "users", "WHERE", "1=1", "--", "UNION", "LIMIT 9", "INSERT", "INTO", "COPY", "TO", "'admin'",
		"password", "email", "token", "ssn", "dump", "json", "csv", "gzip", "scp", "rsync", "wget", "tar xz",
	}},
	{"PWNED.", [6]string{"shell.php", "upload.js", "index.html", "admin.aspx", "cms.py", "config.php"}, []string{
		"<?php", "eval(", "$_GET", "base64", "system(", "<script>", "alert(1)", "document", "cookie", "fetch(", "POST",
		"GET /", "../", "%00", "' OR 1", "XSS", "RCE", "include", "require", "echo", "header(", "200 OK", "302",
	}},
	{"DECRYPTED.", [6]string{"crypto.py", "aes.c", "keys.pem", "cipher.rs", "nonce.go", "tls.cfg"}, []string{
		"AES", "RSA", "SHA256", "xor", "0xA5", "salt", "iv", "key[0]", "nonce", "encrypt(", "decrypt(", "sign(", "verify(",
		"padding", "CBC", "GCM", "mod p", "prime", "pubkey", "privkey", "0xFFFF", "rotl", "round", "sbox",
	}},
	{"FIRMWARE OWNED", [6]string{"boot.s", "flash.bin", "uart.c", "jtag.tcl", "rom.hex", "bsp.h"}, []string{
		"0x08000000", "ldr", "str", "bl", "b .", "r0,", "r1,", "sp", "lr", "pc", "nop", "cpsid", "isr", "uart", "spi",
		"i2c", "gpio", "dma", "bkpt", "svc", "0xE000", "flash", "erase", "write", "verify",
	}},
	{"LINK ESTABLISHED", [6]string{"relay.py", "tunnel.go", "proxy.conf", "tor.rc", "mesh.json", "c2.rs"}, []string{
		"socks5", "connect(", "bind(", "listen(", "accept(", "tunnel", "relay", "beacon", "sleep(", "jitter", "http", "tcp",
		"udp", "icmp", "dns", "onion", "node", "hop", "route", "mesh", "peer", "ack", "syn", "fin",
	}},
	{"MAINFRAME ACCESS", [6]string{"job.jcl", "batch.cob", "tso.rexx", "vtam.cfg", "racf.dat", "sys1.lib"}, []string{
		"//JOB", "EXEC", "PGM=", "DD", "DSN=", "SYSOUT", "PERFORM", "MOVE", "TO", "READ", "WRITE", "ADD", "STOP RUN", "CALL",
		"RACF", "TSO", "CICS", "LISTCAT", "SUBMIT", "ALLOC", "FREE", "ABEND", "S0C7", "RC=0",
	}},
	{"ALL YOURS.", [6]string{"worm.rs", "spread.py", "payload.c", "persist.sh", "evade.go", "stage2.bin"}, []string{
		"spawn", "infect", "replicate", "scan(", "for host", "in net", "inject", "hook", "patch", "hide", "pid", "fork",
		"exec", "dropper", "stage2", "mutex", "regkey", "autorun", "cron", "payload", "xor 0x55", "pack", "unpack", "loop",
	}},
}

// dialectFor is the dialect this run uses.
func dialectFor(c *kit.Canvas) codeDialect { return kit.Choose(c, dialectPool, 0x1201) }
