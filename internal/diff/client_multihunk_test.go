package diff

import (
	"strings"
	"testing"
)

func TestCompareTrimMultiHunkKeepsOnValidatingBoundaries(t *testing.T) {
	before := "" +
		"const {onProgress, onAbort, onInit, onError, onComplete, onValidating} = await useUpload(url, customFile, {\n" +
		"                    asset: asset,\n" +
		"                });\n" +
		"\n" +
		"                onProgress((percentage) => {\n" +
		"                    if (isMounted) {\n" +
		"                        setFiles((previousFiles) => [...previousFiles]);\n" +
		"                    }\n" +
		"\n" +
		"                });\n" +
		"\n" +
		"                onValidating(() => {\n" +
		"                    if (!isMounted) return;\n" +
		"\n" +
		"                    customFile.validating = true;\n" +
		"                    setFiles((previousFiles) => [...previousFiles] as Files);\n" +
		"                });\n" +
		"\n" +
		"                onInit((session: UploadSession) => {\n" +
		"                    return session.id;\n" +
		"                });\n" +
		"\n" +
		"                onError((message: string) => {\n" +
		"                    customFile.progress = 100;\n" +
		"                    customFile.validating = false;\n" +
		"                    customFile.response = message;\n" +
		"                    customFile.errorMessage = message;\n" +
		"                });\n"
	after := "" +
		"const {onProgress, onAbort, onInit, onError, onComplete} = await useUpload(url, customFile, {\n" +
		"                    asset: asset,\n" +
		"                });\n" +
		"\n" +
		"                onProgress((percentage) => {\n" +
		"                    if (isMounted) {\n" +
		"                        setFiles((previousFiles) => [...previousFiles]);\n" +
		"                    }\n" +
		"\n" +
		"                });\n" +
		"\n" +
		"                onInit((session: UploadSession) => {\n" +
		"                    return session.id;\n" +
		"                });\n" +
		"\n" +
		"                onError((message: string) => {\n" +
		"                    customFile.progress = 100;\n" +
		"                    customFile.response = message;\n" +
		"                    customFile.errorMessage = message;\n" +
		"                });\n"

	result, err := Compare(before, after, "trim")
	if err != nil {
		t.Fatal(err)
	}

	removed := removedLeftTexts(result.Rows)
	if !containsText(removed, "onValidating(() => {") {
		t.Fatalf("missing onValidating removal in %+v", removed)
	}
	if !containsText(removed, "                });") {
		t.Fatal("expected onValidating closing }); removed")
	}

	for _, row := range result.Rows {
		left := joinSeg(row.Left)
		if !strings.Contains(left, "onValidating(() => {") {
			continue
		}
		if strings.HasPrefix(strings.TrimLeft(left, " \t"), "});") {
			t.Fatalf("change slid onto preceding });: %q", left)
		}
		if hasAnyKind(row.Left, KindRemoved) && strings.Contains(left, "});") &&
			!strings.Contains(left, "onValidating") {
			// preceding onProgress closer must stay unchanged
			t.Fatalf("preceding }); marked removed: %+v", row.Left)
		}
	}

	progressCloseUnchanged := false
	for _, row := range result.Rows {
		if joinSeg(row.Left) != "                });" {
			continue
		}
		if hasAnyKind(row.Left, KindRemoved) {
			continue
		}
		progressCloseUnchanged = true
	}
	if !progressCloseUnchanged {
		t.Fatal("expected unchanged onProgress closing });")
	}
}
