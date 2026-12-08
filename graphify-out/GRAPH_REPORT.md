# Graph Report - misc-app  (2026-12-08)

## Corpus Check
- 61 files · ~28,213 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .xml 1)

## Summary
- 516 nodes · 1484 edges · 23 communities (18 shown, 5 thin omitted)
- Extraction: 87% EXTRACTED · 13% INFERRED · 0% AMBIGUOUS · INFERRED: 197 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `dd19465d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- utc2local/main_test.go
- http-middleware/main_test.go
- postprocess_test.go
- spinner_test.go
- context.Context
- testing.T
- pdf2md/helpers_test.go
- models.go
- github.com/khofesh/misc-app
- opencode.json
- Remover
- pdf2md/main.go
- image.Image
- render.go
- clean.go
- gen.sh
- layout.go
- Block
- Page
- extract.go
- textLines

## God Nodes (most connected - your core abstractions)
1. `Page` - 27 edges
2. `Remover` - 22 edges
3. `Block` - 21 edges
4. `Line` - 21 edges
5. `sp()` - 15 edges
6. `Span` - 15 edges
7. `Converter` - 14 edges
8. `Rect` - 14 edges
9. `newLine()` - 13 edges
10. `New()` - 12 edges

## Surprising Connections (you probably didn't know these)
- `run()` --calls--> `IsImage()`  [EXTRACTED]
  cmd/img2text/main.go → internal/img2text/img2text.go
- `processFile()` --calls--> `Decode()`  [EXTRACTED]
  cmd/rmbg/main.go → internal/rmbg/preprocess.go
- `parseFlags()` --calls--> `ParseHexColor()`  [EXTRACTED]
  cmd/rmbg/main.go → internal/rmbg/postprocess.go
- `processFile()` --calls--> `Threshold()`  [EXTRACTED]
  cmd/rmbg/main.go → internal/rmbg/postprocess.go
- `encodeOutput()` --calls--> `ApplyAlpha()`  [EXTRACTED]
  cmd/rmbg/main.go → internal/rmbg/postprocess.go

## Import Cycles
- None detected.

## Communities (23 total, 5 thin omitted)

### Community 0 - "utc2local/main_test.go"
Cohesion: 0.09
Nodes (7): main(), TestMainConvertsFile(), defaultHost(), main(), IsImage(), TestIsImage(), imageData

### Community 1 - "http-middleware/main_test.go"
Cohesion: 0.22
Nodes (9): admin(), home(), logRequest(), main(), requireBasicAuthentication(), serverHeader(), TestLogRequest(), TestRequireBasicAuthentication() (+1 more)

### Community 2 - "postprocess_test.go"
Cohesion: 0.08
Nodes (31): Apply(), exifOrientation(), Orientation(), normalize(), ApplyAlpha(), Blend(), blend(), MaskToGray() (+23 more)

### Community 3 - "spinner_test.go"
Cohesion: 0.10
Nodes (20): main(), convertToTimezone(), main(), showHelp(), runMain(), TestConvertToTimezone(), TestConvertToTimezoneInvalid(), TestMainInvalidTime() (+12 more)

### Community 4 - "context.Context"
Cohesion: 0.08
Nodes (23): convert(), run(), TestRun(), Client, atLineStartOrSpace(), collapseSpace(), ensureNewline(), isHTMLSpace() (+15 more)

### Community 5 - "testing.T"
Cohesion: 0.10
Nodes (41): readOutput(), runMain(), setupDir(), TestDecode(), TestDecodeInvalidEscape(), TestEncode(), TestFlagValidation(), TestMainProcess() (+33 more)

### Community 6 - "pdf2md/helpers_test.go"
Cohesion: 0.18
Nodes (20): TestBodySize(), TestRemoveHeadersFooters(), TestApplyLinks(), newLine(), blockTexts(), bold(), equalStrings(), italic() (+12 more)

### Community 7 - "models.go"
Cohesion: 0.13
Nodes (19): CacheDir(), customSpec(), download(), ensureModel(), isModelPath(), Lookup(), ModelPath(), RegistryNames() (+11 more)

### Community 10 - "Remover"
Cohesion: 0.09
Nodes (25): encodeOutput(), isJPEG(), isSupportedImage(), main(), outputBase(), parseFlags(), processDir(), processFile() (+17 more)

### Community 11 - "pdf2md/main.go"
Cohesion: 0.12
Nodes (21): main(), isPDF(), isTerminal(), main(), parseFlags(), processDir(), processFile(), run() (+13 more)

### Community 12 - "image.Image"
Cohesion: 0.12
Nodes (19): parsePageRanges(), selectPages(), TestFontStyle(), TestParseHOCR(), TestParsePageRanges(), cleanFontName(), fontStyle(), stringsReader() (+11 more)

### Community 13 - "render.go"
Cohesion: 0.16
Nodes (23): normTitle(), firstHeading(), collapseSpace(), needsSpace(), emphasize(), escapeInline(), escapeStart(), escapeURL() (+15 more)

### Community 14 - "clean.go"
Cohesion: 0.19
Nodes (8): dehyphenate(), joinLines(), mergeAcrossPages(), normalizeSpans(), normalizeText(), removeHeadersFooters(), TestJoinLines(), TestNormalizeText()

### Community 18 - "layout.go"
Cohesion: 0.23
Nodes (15): aligned(), buildBlocks(), cells(), centerY(), columnOf(), detectColumns(), imageFrags(), mergeRows() (+7 more)

### Community 19 - "Block"
Cohesion: 0.30
Nodes (7): attachCaptions(), hasLetter(), isBoldHeading(), isSizeHeading(), listLevels(), Block, classifier

### Community 20 - "Page"
Cohesion: 0.24
Nodes (8): bodySize(), parallel(), TestNeedsOCR(), placeImages(), leadingRatio(), needsOCR(), Page, Stats

### Community 21 - "extract.go"
Cohesion: 0.18
Nodes (6): TestFormatPages(), formatPages(), titleBBox(), BlockKind, ImageRef, Rect

### Community 22 - "textLines"
Cohesion: 0.46
Nodes (7): newClassifier(), para(), TestAttachCaptions(), TestClassify(), TestClassifyOutline(), TestMergeAcrossPages(), textLines()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/khofesh/misc-app`
  These have ≤1 connection - possible missing edges. (Counts symbols only; 52 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Remover` connect `Remover` to `postprocess_test.go`, `models.go`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **What connects `github.com/khofesh/misc-app` to the rest of the system?**
  _1 weakly-connected nodes found - possible missing edges._
- **Should `utc2local/main_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.09437386569872959 - nodes in this community are weakly interconnected._
- **Why does `Page` connect `Page` to `context.Context`, `pdf2md/helpers_test.go`, `image.Image`, `render.go`, `clean.go`, `layout.go`, `Block`, `extract.go`, `textLines`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Should `postprocess_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07678075855689177 - nodes in this community are weakly interconnected._
- **Why does `Line` connect `layout.go` to `pdf2md/helpers_test.go`, `render.go`, `Block`, `Page`, `extract.go`, `textLines`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `spinner_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.0957983193277311 - nodes in this community are weakly interconnected._