package diff

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/dop251/goja"
)

var (
	bundleOnce sync.Once
	bundleErr  error
	bundleMu   sync.Mutex
	bundleVM   *goja.Runtime
)

// Compare runs the embedded jbdiff engine and returns side-by-side rows.
func Compare(before, after, policy string) (Result, error) {
	if policy == "" {
		policy = "default"
	}
	before = normalizeLineEndings(before)
	after = normalizeLineEndings(after)
	if err := ensureBundle(); err != nil {
		return Result{}, err
	}

	bundleMu.Lock()
	defer bundleMu.Unlock()

	fn, ok := goja.AssertFunction(bundleVM.Get("compareRowsJSON"))
	if !ok {
		return Result{}, fmt.Errorf("jbdiff bundle: compareRowsJSON missing")
	}
	value, err := fn(
		goja.Undefined(),
		bundleVM.ToValue(before),
		bundleVM.ToValue(after),
		bundleVM.ToValue(policy),
	)
	if err != nil {
		return Result{}, fmt.Errorf("jbdiff: %w", err)
	}
	raw, ok := value.Export().(string)
	if !ok {
		return Result{}, fmt.Errorf("jbdiff: expected JSON string")
	}
	var result Result
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return Result{}, fmt.Errorf("jbdiff json: %w", err)
	}
	result.Rows = demoteEqualChangeRows(result.Rows)
	return result, nil
}

func ensureBundle() error {
	bundleOnce.Do(func() {
		runtime := goja.New()
		if _, err := runtime.RunString(bundleSource); err != nil {
			bundleErr = fmt.Errorf("jbdiff bundle: %w", err)
			return
		}
		if _, ok := goja.AssertFunction(runtime.Get("compareRowsJSON")); !ok {
			bundleErr = fmt.Errorf("jbdiff bundle: compareRowsJSON missing")
			return
		}
		bundleVM = runtime
	})
	return bundleErr
}

func normalizeLineEndings(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}
