# Graph Report - misc-app  (2026-12-08)

## Corpus Check
- 61 files · ~28,213 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .xml 1)

## Summary
- 515 nodes · 1510 edges · 18 communities (14 shown, 4 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 248 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `af0aac98`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- utc2local/main_test.go
- http-middleware/main_test.go
- postprocess_test.go
- spinner_test.go
- context.Context
- testing.T
- Line
- models.go
- github.com/khofesh/misc-app
- opencode.json
- Remover
- pdf2md/main.go
- image.Image
- render.go
- html2text.go
- gen.sh
- utc2local/main_test.go

## God Nodes (most connected - your core abstractions)
1. `Page` - 27 edges
2. `Line` - 22 edges
3. `Remover` - 22 edges
4. `Block` - 21 edges
5. `Converter` - 16 edges
6. `Span` - 15 edges
7. `sp()` - 15 edges
8. `Rect` - 14 edges
9. `renderBlock()` - 13 edges
10. `buildFragments()` - 12 edges

## Surprising Connections (you probably didn't know these)
- `config` --references--> `Device`  [EXTRACTED]
  cmd/rmbg/main.go → internal/rmbg/runtime.go
- `run()` --calls--> `New()`  [EXTRACTED]
  cmd/rmbg/main.go → internal/rmbg/remover.go
- `parseFlags()` --calls--> `Device`  [EXTRACTED]
  cmd/rmbg/main.go → internal/rmbg/runtime.go
- `processDir()` --references--> `Remover`  [EXTRACTED]
  cmd/rmbg/main.go → internal/rmbg/remover.go
- `processFile()` --references--> `Remover`  [EXTRACTED]
  cmd/rmbg/main.go → internal/rmbg/remover.go

## Import Cycles
- None detected.

## Communities (18 total, 4 thin omitted)

### Community 0 - "utc2local/main_test.go"
Cohesion: 0.08
Nodes (13): main(), TestMainConvertsFile(), convert(), defaultHost(), main(), run(), TestRun(), Client (+5 more)

### Community 1 - "http-middleware/main_test.go"
Cohesion: 0.22
Nodes (9): admin(), home(), logRequest(), main(), requireBasicAuthentication(), serverHeader(), TestLogRequest(), TestRequireBasicAuthentication() (+1 more)

### Community 2 - "postprocess_test.go"
Cohesion: 0.07
Nodes (41): encodeOutput(), isJPEG(), isSupportedImage(), main(), outputBase(), parseFlags(), processDir(), processFile() (+33 more)

### Community 3 - "spinner_test.go"
Cohesion: 0.18
Nodes (10): main(), captureStdout(), TestNewDefaults(), TestRestart(), TestSetters(), TestStartStop(), TestStartTwiceIsNoop(), TestStopWithoutStartIsNoop() (+2 more)

### Community 4 - "context.Context"
Cohesion: 0.11
Nodes (20): bodySize(), mergeAcrossPages(), removeHeadersFooters(), firstHeading(), parallel(), extractImages(), placeImages(), leadingRatio() (+12 more)

### Community 5 - "testing.T"
Cohesion: 0.11
Nodes (39): readOutput(), runMain(), setupDir(), TestDecode(), TestDecodeInvalidEscape(), TestEncode(), TestFlagValidation(), TestMainProcess() (+31 more)

### Community 6 - "Line"
Cohesion: 0.09
Nodes (45): para(), TestAttachCaptions(), TestBodySize(), TestClassify(), TestClassifyOutline(), TestMergeAcrossPages(), TestRemoveHeadersFooters(), TestApplyLinks() (+37 more)

### Community 7 - "models.go"
Cohesion: 0.13
Nodes (19): CacheDir(), customSpec(), download(), ensureModel(), isModelPath(), Lookup(), ModelPath(), RegistryNames() (+11 more)

### Community 10 - "Remover"
Cohesion: 0.11
Nodes (15): meanAbsGrayDiff(), TestCPUvsCUDA(), fixture(), ortLibPath(), BenchmarkRemove(), meanAlpha(), TestRemoveIntegration(), destroyTensors() (+7 more)

### Community 11 - "pdf2md/main.go"
Cohesion: 0.10
Nodes (29): isPDF(), isTerminal(), main(), parseFlags(), processDir(), processFile(), run(), New() (+21 more)

### Community 12 - "image.Image"
Cohesion: 0.10
Nodes (18): TestFontStyle(), TestParseHOCR(), cleanFontName(), fontStyle(), stringsReader(), attr(), bboxAttr(), floats() (+10 more)

### Community 13 - "render.go"
Cohesion: 0.15
Nodes (26): attachCaptions(), hasLetter(), isBoldHeading(), isSizeHeading(), listLevels(), newClassifier(), normTitle(), collapseSpace() (+18 more)

### Community 14 - "html2text.go"
Cohesion: 0.15
Nodes (13): atLineStartOrSpace(), collapseSpace(), ensureNewline(), isHTMLSpace(), writeChildren(), writeInline(), writeNode(), dehyphenate() (+5 more)

### Community 17 - "utc2local/main_test.go"
Cohesion: 0.14
Nodes (11): main(), convertToTimezone(), main(), showHelp(), runMain(), TestConvertToTimezone(), TestConvertToTimezoneInvalid(), TestMainInvalidTime() (+3 more)

## Knowledge Gaps
- **1 isolated node(s):** `github.com/khofesh/misc-app`
  These have ≤1 connection - possible missing edges. (Counts symbols only; 46 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Remover` connect `Remover` to `postprocess_test.go`, `models.go`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **What connects `github.com/khofesh/misc-app` to the rest of the system?**
  _1 weakly-connected nodes found - possible missing edges._
- **Should `utc2local/main_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08294930875576037 - nodes in this community are weakly interconnected._
- **Why does `Page` connect `context.Context` to `pdf2md/main.go`, `image.Image`, `render.go`, `Line`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `postprocess_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07259528130671507 - nodes in this community are weakly interconnected._
- **Why does `Line` connect `Line` to `context.Context`, `pdf2md/main.go`, `image.Image`, `render.go`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `context.Context` be split into smaller, more focused modules?**
  _Cohesion score 0.10609756097560975 - nodes in this community are weakly interconnected._