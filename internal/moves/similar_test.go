package moves

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/moves/lang"
)

func TestLineSimilarityRenameTolerant(t *testing.T) {
	p := lang.ForPath("a.php")
	a := lang.Tokenize(`$blobName = $export->getBlobPath();`, p)
	b := lang.Tokenize(`$name = $file->getBlobPath();`, p)
	sim := LineSimilarity(a, b)
	if sim < 0.5 {
		t.Fatalf("sim=%v", sim)
	}
}

func TestLineSimilarityRejectsUnrelated(t *testing.T) {
	p := lang.ForPath("a.php")
	a := lang.Tokenize(`return $response;`, p)
	b := lang.Tokenize(`class Foo extends Bar`, p)
	if LineSimilarity(a, b) >= lineSimMin {
		t.Fatal("unrelated lines should not match")
	}
}
