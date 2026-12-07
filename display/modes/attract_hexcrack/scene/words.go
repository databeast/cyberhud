package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The cracking window's wording. The title fits 24 glyphs, the password 14, the
// attempt label 8 and the verdict 14.
type crackWords struct {
	title    string // what is being attacked, and how
	password string // what falls out of the wall of hex
	attempt  string // label of the running attempt counter
	verdict  string // the flash when it falls
}

var crackPool = []crackWords{
	{"BRUTE-FORCE :: SHA-512", "N30N_GH0ST!!", "ATTEMPT", "ACCESS GRANTED"},
	{"DICTIONARY :: NTLM", "Tr0ub4dor&3", "WORD", "HASH CRACKED"},
	{"RAINBOW TABLE :: MD5", "sunsh1n3_99", "LOOKUP", "KEY RECOVERED"},
	{"BRUTE-FORCE :: AES-256", "0xC0FFEE_B4BE", "KEY", "VAULT UNSEALED"},
	{"MASK ATTACK :: WPA2", "h4ck_th3_pl4n", "PSK", "NETWORK JOINED"},
	{"BRUTE-FORCE :: RSA-2048", "pr1m3_t1m3", "FACTOR", "PRIVATE KEY OUT"},
	{"CREDENTIAL STUFFING", "Passw0rd!2049", "LOGIN", "ADMIN SESSION"},
	{"BRUTE-FORCE :: BCRYPT", "m4tr1x_r41n", "ROUND", "PASSWORD FOUND"},
	{"PIN SWEEP :: 8 DIGITS", "73914062", "PIN", "LOCK RELEASED"},
	{"ENTROPY ATTACK :: TLS", "sh4d0w_c4t!", "NONCE", "SESSION OPEN"},
}

// crackFor is the wording this run uses.
func crackFor(c *kit.Canvas) crackWords { return kit.Choose(c, crackPool, 0x701) }
