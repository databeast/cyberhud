package host

import "testing"

func TestWebAddrFrom(t *testing.T) {
	cases := map[string]struct {
		port  Port
		lan   bool
		found bool
	}{
		"CYBERHUDWEB_ADDR=0.0.0.0:9000\n":                        {9000, true, true},
		"# note\nCYBERHUDWEB_ADDR=\"127.0.0.1:8081\"\n":          {8081, false, true},
		"CYBERHUDWEB_ADDR=[::]:7000":                             {7000, true, true},
		"CYBERHUDWEB_ADDR=[::1]:7001":                            {7001, false, true},
		"CYBERHUDWEB_ADDR=localhost:7002":                        {7002, false, true},
		"CYBERHUDWEB_ADDR=:7003":                                 {7003, true, true},
		"CYBERHUDWEB_ADDR=192.168.1.20:9001":                     {9001, true, true},
		"CYBERHUDWEB_ADDR=a:1\nCYBERHUDWEB_ADDR=b:2\n":           {2, true, true},
		"CYBERHUDWEB_ADDR=nonsense\n":                            {0, false, false},
		"OTHER=1:2\n":                                            {0, false, false},
		"":                                                       {0, false, false},
		"CYBERHUDWEB_ADDR=host:0\nCYBERHUDWEB_ADDR=host:99999\n": {0, false, false},
	}
	for text, want := range cases {
		port, lan, found := webAddrFrom(text)
		if port != want.port || lan != want.lan || found != want.found {
			t.Errorf("webAddrFrom(%q) = %d, %v, %v; want %d, %v, %v", text, port, lan, found, want.port, want.lan, want.found)
		}
	}
}
