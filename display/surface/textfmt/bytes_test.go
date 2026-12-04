package textfmt

import "testing"

func TestBytes(t *testing.T) {
	const gib = uint64(1) << 30
	cases := []struct {
		n    uint64
		unit ByteUnit
		want string
	}{
		{0, ByteUnitAuto, "0B"},
		{512, ByteUnitAuto, "512B"},
		{1024, ByteUnitAuto, "1.0K"},
		{1536, ByteUnitAuto, "1.5K"},
		{12 * gib, ByteUnitAuto, "12G"},
		{931 * gib, ByteUnitAuto, "931G"},
		{gib + gib/2, ByteUnitAuto, "1.5G"},
		{1000, ByteUnitSI, "1.0KB"},
		{12_400_000_000, ByteUnitSI, "12GB"},
		{gib, ByteUnitIEC, "1.0GiB"},
		{931 * gib, ByteUnitIEC, "931GiB"},
		{gib, ByteUnit("bogus"), "1.0G"}, // unknown unit falls back to auto
	}
	for _, c := range cases {
		if got := Bytes(c.n, c.unit); got != c.want {
			t.Errorf("Bytes(%d, %q) = %q, want %q", c.n, c.unit, got, c.want)
		}
	}
}

func TestByteUnitNames(t *testing.T) {
	got := ByteUnitNames()
	want := []string{"auto", "si", "iec"}
	if len(got) != len(want) {
		t.Fatalf("ByteUnitNames() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ByteUnitNames() = %v, want %v", got, want)
		}
	}
}
