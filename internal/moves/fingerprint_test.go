package moves

import "testing"

func TestFingerprintAbstractsIdentifiers(t *testing.T) {
	a := Fingerprint(`$memoryCurrent = $this->readCgroupInt('memory.current');`)
	b := Fingerprint(`$memoryCurrent = $this->readInt('memory.current');`)
	if a != b {
		t.Fatalf("renamed call should match:\n%q\n%q", a, b)
	}
	if a != `¤=¤->¤('memory.current');` {
		t.Fatalf("fingerprint=%q", a)
	}
}

func TestFingerprintKeepsDistinctStrings(t *testing.T) {
	a := Fingerprint(`$this->readInt('memory.current');`)
	b := Fingerprint(`$this->readInt('memory.max');`)
	if a == b {
		t.Fatal("different string literals must not collide")
	}
}

func TestFingerprintMethodRename(t *testing.T) {
	a := Fingerprint(`public function sampleContainer(float $now): ?array`)
	b := Fingerprint(`public function sample(float $now): ?array`)
	if a != b {
		t.Fatalf("method rename should match:\n%q\n%q", a, b)
	}
}

func TestFingerprintStripsWhitespace(t *testing.T) {
	a := Fingerprint("  foo(\n\tbar ) ")
	b := Fingerprint("foo(bar)")
	if a != b {
		t.Fatalf("%q vs %q", a, b)
	}
}
