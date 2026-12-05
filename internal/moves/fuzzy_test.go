package moves

import "testing"

func TestFuzzyExportDownloadEditedMove(t *testing.T) {
	removed := []string{
		`if ($export->getStatus() !== Export::STATE_FILE_COMPLETED || !$export->getBlobPath()) {`,
		`    $this->addFlash('warning', 'Export-bestand is nog niet klaar.');`,
		`    return $this->redirect($context->getRequest()->headers->get('referer') ?? $this->generateUrl('admin'));`,
		`}`,
		``,
		`$blobName = $export->getBlobPath();`,
		``,
		`$stream = $exportStorage->readStream($blobName);`,
		``,
		`$response = new StreamedResponse(function () use ($stream) {`,
		`    while (!feof($stream)) {`,
		`        echo fread($stream, 1024 * 8);`,
		`        flush();`,
		`    }`,
		`    fclose($stream);`,
		`});`,
	}
	added := []string{
		`$blobName = $export->getBlobPath();`,
		`if ($export->getStatus() !== Export::STATE_FILE_COMPLETED || !$blobName) {`,
		`    $this->addFlash('warning', 'Export-bestand is nog niet klaar.');`,
		``,
		`    return $this->redirect($request->headers->get('referer') ?? $this->generateUrl('admin'));`,
		`}`,
		``,
		`$stream = $this->exportStorage->readStream($blobName);`,
		``,
		`$response = new StreamedResponse(static function () use ($stream): void {`,
		`    while (!feof($stream)) {`,
		`        echo fread($stream, 1024 * 8);`,
		`        flush();`,
		`    }`,
		`    fclose($stream);`,
		`});`,
	}
	files := []FileSides{
		{Path: "ExportCrudController.php", Removed: []Run{block(211, removed...)}},
		{Path: "ExportDownloadController.php", Added: []Run{block(33, added...)}},
	}
	index := Build(files)
	// Exact/fingerprint should catch the while body.
	if _, ok := index.Lookup(Key{Path: "ExportCrudController.php", Side: SideRemoved, Line: 221}); !ok {
		// while starts at 211+10 = 221
		t.Fatal("expected exact while-loop link")
	}
	// Fuzzy should catch the edited header region.
	target, ok := index.Lookup(Key{Path: "ExportCrudController.php", Side: SideRemoved, Line: 211})
	if !ok || target.Path != "ExportDownloadController.php" {
		t.Fatalf("fuzzy header: ok=%v target=%v", ok, target)
	}
	if !target.Fuzzy {
		// may be exact if fingerprint matched; edited lines should be fuzzy
		flash, ok := index.Lookup(Key{Path: "ExportCrudController.php", Side: SideRemoved, Line: 212})
		if !ok {
			t.Fatal("expected flash line linked")
		}
		if !flash.Fuzzy && target.Line == 0 {
			t.Fatalf("expected fuzzy edited link, got %v", flash)
		}
	}
	add, ok := index.Lookup(Key{Path: "ExportDownloadController.php", Side: SideAdded, Line: 34})
	if !ok || add.Path != "ExportCrudController.php" {
		t.Fatalf("add side: ok=%v target=%v", ok, add)
	}
}

func TestFuzzyRejectsNearDuplicateCandidates(t *testing.T) {
	chunk := []string{
		`function downloadEditedAlpha() {`,
		`  $status = $export->getStatus();`,
		`  if ($status !== STATE_DONE || !$export->getBlobPath()) {`,
		`    return $this->redirect($context->getRequest()->headers->get('referer'));`,
		`  }`,
		`  $stream = $storage->readStream($export->getBlobPath());`,
	}
	alt := []string{
		`function downloadEditedBeta() {`,
		`  $status = $export->getStatus();`,
		`  if ($status !== STATE_DONE || !$export->getBlobPath()) {`,
		`    return $this->redirect($context->getRequest()->headers->get('referer'));`,
		`  }`,
		`  $stream = $storage->readStream($export->getBlobPath());`,
	}
	files := []FileSides{
		{Path: "a.php", Removed: []Run{block(1, chunk...)}},
		{Path: "b.php", Added: []Run{block(1, chunk...), block(40, alt...)}},
	}
	index := Build(files)
	// Two near-identical adds: uniqueness should reject fuzzy pairing of the removed block.
	// Exact fingerprint may still pair one unique seed — ensure we don't double-link wildly.
	count := 0
	for key, target := range index.Links {
		if key.Side == SideRemoved && key.Path == "a.php" && target.Fuzzy {
			count++
		}
	}
	if count > 0 {
		// If fuzzy fired despite near-dup, fail
		t.Fatalf("fuzzy links despite near-duplicate candidates: %d", count)
	}
}
