package moves

import "testing"

func block(start int, texts ...string) Run {
	lines := make([]Line, len(texts))
	for i, text := range texts {
		lines[i] = Line{Line: start + i, Text: text}
	}
	return Run{Lines: lines}
}

func uniqueChunk() []string {
	return []string{
		"func moveMeUnique() {",
		"  alphaValue := 42",
		"  betaValue := alphaValue + 1",
		"  return betaValue",
		"}",
	}
}

func TestBuildCrossFileMove(t *testing.T) {
	chunk := uniqueChunk()
	files := []FileSides{
		{Path: "old.go", Removed: []Run{block(10, chunk...)}},
		{Path: "new.go", Added: []Run{block(20, chunk...)}},
	}
	index := Build(files)
	target, ok := index.Lookup(Key{Path: "old.go", Side: SideRemoved, Line: 10})
	if !ok || target.Path != "new.go" || target.Line != 20 || target.Side != SideAdded {
		t.Fatalf("target=%v ok=%v", target, ok)
	}
	back, ok := index.Lookup(Key{Path: "new.go", Side: SideAdded, Line: 21})
	if !ok || back.Path != "old.go" || back.Line != 11 {
		t.Fatalf("back=%v ok=%v", back, ok)
	}
	if !index.Files["old.go"] || !index.Files["new.go"] {
		t.Fatal("files marker")
	}
}

func TestBuildSameFileMove(t *testing.T) {
	chunk := uniqueChunk()
	files := []FileSides{{
		Path:    "a.go",
		Removed: []Run{block(1, chunk...)},
		Added:   []Run{block(40, chunk...)},
	}}
	index := Build(files)
	target, ok := index.Lookup(Key{Path: "a.go", Side: SideRemoved, Line: 1})
	if !ok || target.Line != 40 {
		t.Fatalf("target=%v ok=%v", target, ok)
	}
}

func TestBuildIgnoresIndentation(t *testing.T) {
	files := []FileSides{
		{Path: "a.go", Removed: []Run{block(1,
			"func xUnique() {", "return valueOne", "return valueTwo", "// done here", "}",
		)}},
		{Path: "b.go", Added: []Run{block(1,
			"\tfunc xUnique() {", "\t\treturn valueOne", "\t\treturn valueTwo", "\t// done here", "\t}",
		)}},
	}
	index := Build(files)
	if _, ok := index.Lookup(Key{Path: "a.go", Side: SideRemoved, Line: 1}); !ok {
		t.Fatal("expected indent-insensitive match")
	}
}

func TestBuildRequiresFourNonTrivial(t *testing.T) {
	// 3 non-trivial lines is not enough after fine-tune.
	files := []FileSides{
		{Path: "a.go", Removed: []Run{block(1, "func a() {", "  return 1", "  // done", "}")}},
		{Path: "b.go", Added: []Run{block(1, "func a() {", "  return 1", "  // done", "}")}},
	}
	if !Build(files).Empty() {
		t.Fatal("3 non-trivial block should not match")
	}
}

func TestBuildRejectsTrivialOnly(t *testing.T) {
	files := []FileSides{
		{Path: "a.go", Removed: []Run{block(1, "}", ")", "},")}},
		{Path: "b.go", Added: []Run{block(1, "}", ")", "},")}},
	}
	if !Build(files).Empty() {
		t.Fatal("trivial-only should not match")
	}
}

func TestBuildCrossFileWhenSameFileHasOtherMove(t *testing.T) {
	cross := uniqueChunk()
	local := []string{
		"func localOnlyMove() {",
		"  localAlpha := 1",
		"  localBeta := 2",
		"  return localAlpha + localBeta",
		"}",
	}
	files := []FileSides{
		{
			Path:    "a.go",
			Removed: []Run{block(1, cross...), block(30, local...)},
			Added:   []Run{block(80, local...)},
		},
		{Path: "b.go", Added: []Run{block(10, cross...)}},
	}
	index := Build(files)
	target, ok := index.Lookup(Key{Path: "a.go", Side: SideRemoved, Line: 1})
	if !ok || target.Path != "b.go" {
		t.Fatalf("want b.go, got %v ok=%v", target, ok)
	}
	localTarget, ok := index.Lookup(Key{Path: "a.go", Side: SideRemoved, Line: 30})
	if !ok || localTarget.Path != "a.go" || localTarget.Line != 80 {
		t.Fatalf("local=%v ok=%v", localTarget, ok)
	}
}

func TestBuildRejectsDuplicatedBoilerplate(t *testing.T) {
	chunk := uniqueChunk()
	files := []FileSides{
		{Path: "a.go", Removed: []Run{block(1, chunk...), block(20, chunk...)}},
		{Path: "b.go", Added: []Run{block(1, chunk...), block(20, chunk...)}},
	}
	if !Build(files).Empty() {
		t.Fatal("duplicated seeds should not pair")
	}
}

func TestBuildMatchesRenamedExtract(t *testing.T) {
	// ProcSampler→CgroupSampler style: same shape, renamed methods/calls.
	removed := []string{
		`/** @return ContainerSample|null null when no cgroup v2 hierarchy is mounted */`,
		`public function sampleContainer(float $now): ?array`,
		`{`,
		`$memoryCurrent = $this->readCgroupInt('memory.current');`,
		`$cpuUsageUsec = $this->readCgroupStat('cpu.stat', 'usage_usec');`,
		``,
		`if ($memoryCurrent === null && $cpuUsageUsec === null) {`,
		`    return null;`,
		`}`,
		``,
		`// Working set like kubectl top / the OOM killer see it: page cache that can be dropped is excluded.`,
		`$memoryBytes = null;`,
		`if ($memoryCurrent !== null) {`,
		`    $memoryBytes = max(0, $memoryCurrent - ($this->readCgroupStat('memory.stat', 'inactive_file') ?? 0));`,
		`}`,
	}
	added := []string{
		`/** @return ContainerSample|null null when no cgroup v2 hierarchy is mounted */`,
		`public function sample(float $now): ?array`,
		`{`,
		`$memoryCurrent = $this->readInt('memory.current');`,
		`$cpuUsageUsec = $this->readStat('cpu.stat', 'usage_usec');`,
		``,
		`if ($memoryCurrent === null && $cpuUsageUsec === null) {`,
		`    return null;`,
		`}`,
		``,
		`// Working set like kubectl top / the OOM killer see it: page cache that can be dropped is excluded.`,
		`$memoryBytes = null;`,
		`if ($memoryCurrent !== null) {`,
		`    $memoryBytes = max(0, $memoryCurrent - ($this->readStat('memory.stat', 'inactive_file') ?? 0));`,
		`}`,
	}
	files := []FileSides{
		{Path: "ProcSampler.php", Removed: []Run{block(84, removed...)}},
		{Path: "CgroupSampler.php", Added: []Run{block(32, added...)}},
	}
	index := Build(files)
	target, ok := index.Lookup(Key{Path: "ProcSampler.php", Side: SideRemoved, Line: 85})
	if !ok || target.Path != "CgroupSampler.php" || target.Line != 33 {
		t.Fatalf("sampleContainer→sample: target=%v ok=%v", target, ok)
	}
	mem, ok := index.Lookup(Key{Path: "ProcSampler.php", Side: SideRemoved, Line: 97})
	if !ok || mem.Path != "CgroupSampler.php" || mem.Line != 45 {
		t.Fatalf("memoryBytes region: target=%v ok=%v", mem, ok)
	}
}
