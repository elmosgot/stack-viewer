package moves

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/moves/lang"
)

func TestAlignAllowsInsertedBlankAndDeletedLine(t *testing.T) {
	rem := []Line{
		{Line: 1, Text: `if ($export->getStatus() !== Export::STATE_FILE_COMPLETED || !$export->getBlobPath()) {`},
		{Line: 2, Text: `    $this->addFlash('warning', 'Export-bestand is nog niet klaar.');`},
		{Line: 3, Text: `    return $this->redirect($context->getRequest()->headers->get('referer') ?? $this->generateUrl('admin'));`},
		{Line: 4, Text: `}`},
		{Line: 5, Text: `$blobName = $export->getBlobPath();`},
		{Line: 6, Text: `$stream = $exportStorage->readStream($blobName);`},
		{Line: 7, Text: `$response = new StreamedResponse(function () use ($stream) {`},
	}
	add := []Line{
		{Line: 10, Text: `$blobName = $export->getBlobPath();`},
		{Line: 11, Text: `if ($export->getStatus() !== Export::STATE_FILE_COMPLETED || !$blobName) {`},
		{Line: 12, Text: `    $this->addFlash('warning', 'Export-bestand is nog niet klaar.');`},
		{Line: 13, Text: ``},
		{Line: 14, Text: `    return $this->redirect($request->headers->get('referer') ?? $this->generateUrl('admin'));`},
		{Line: 15, Text: `}`},
		{Line: 16, Text: `$stream = $this->exportStorage->readStream($blobName);`},
		{Line: 17, Text: `$response = new StreamedResponse(static function () use ($stream): void {`},
	}
	remIdx := nonTrivialIndexes(rem)
	addIdx := nonTrivialIndexes(add)
	pairs := AlignNonTrivial(rem, add, remIdx, addIdx, lang.ForPath("a.php"))
	avg, ok := alignmentScore(pairs)
	if !ok {
		t.Fatalf("pairs=%d avg=%v", len(pairs), avg)
	}
}
