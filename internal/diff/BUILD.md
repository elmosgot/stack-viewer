# Rebuilding `jbdiff_bundle.js`

The embedded engine is a minified IIFE from [jbdiff-ts](https://github.com/elmosgot/jbdiff-ts).

```bash
cd /path/to/jbdiff-ts
npm ci
npm run build
npx esbuild scripts/stack-viewer-embed.mjs \
  --bundle --format=iife --platform=neutral --minify \
  --outfile=/path/to/stack-viewer/internal/diff/jbdiff_bundle.js
```

`scripts/stack-viewer-embed.mjs` assigns `globalThis.compareRowsJSON(before, after, policy)`.
