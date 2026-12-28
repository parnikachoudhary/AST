# AST Codebase Mapper

> Explore Go and C++ codebases through call graphs. Trace how functions connect, and isolate the part of the code that matters.


## Why I built this

When I first started exploring large open-source repositories, I found it difficult to understand where to begin. Thousands of files, unfamiliar function relationships, and complex execution paths made it hard to identify which parts of the codebase were worth investigating.

While preparing for open-source programs like GSoC, particularly in Backend and Cloud-Native systems, I wanted a better way to approach this problem: Where should I start reading, and how are the functions connected?

That led me to build AST Codebase Mapper. I developed it while learning Go, working with Tree-sitter, and exploring how syntax trees can be used to understand source code.

The project currently extracts function-level call graphs from Go and C++ code. I've tested its Go support on the go-chi/chi repository and its C++ support on smaller sample projects.

This is v0.1: an attempt to make unfamiliar codebases easier to explore, while being transparent about unresolved calls and the limitations of static analysis.


## What it does

- Parses Go and C++ with tree-sitter and extracts functions, methods, structs, classes, namespaces and interfaces, with file and line, plus the calls between functions.
- Builds a call graph (functions are nodes, calls are edges) and cuts out the neighbourhood of one function: N hops up (callers) and down (callees).
- `-find` and `-hubs` point to likely places to start reading: name matches ranked by how connected they are, the most-called functions, and entry-like functions.
- Exports to the terminal, Graphviz DOT, and JSON.
- Resolves calls conservatively: a call that cannot be matched with confidence is listed by `-v` instead of becoming an edge. This reduces wrong edges, but the limits below still apply.

## Requirements

- Go
- A 64-bit C compiler, because the tree-sitter bindings use CGo.
  - Windows: MSYS2 UCRT64 gcc, with `C:\msys64\ucrt64\bin` on PATH (`gcc --version` should say x86_64).
  - Linux / macOS: gcc or clang.
- Optional: Graphviz, or a DOT preview extension in your editor, to view `.dot` files.

If `go build` fails with a CGo error, the C compiler is the first thing to check.

## Install

```
git clone https://github.com/parnikachoudhary/AST.git
cd AST
go build -o ast-engine .        # Linux / macOS
go build -o ast-engine.exe .    # Windows
```

The commands below use `go run .` from the project folder. After building, you can use the binary instead (`./ast-engine -d ...`).

## Usage

| I want to... | Command |
|---|---|
| See a summary and what could not be resolved | `	go run . -d path/to/repo -v` |
| Find where to start reading | `	go run . -d path/to/repo -hubs` |
| Find functions by name | `	go run . -d path/to/repo -find route` |
| See the neighbourhood of one function | `	go run . -d path/to/repo -symbol Mux::routeHTTP -depth 2` |
| Save that graph | `... -symbol Mux::routeHTTP -depth 2 -o graph.dot` (or `.json`) |
| Inspect one file | `	go run . -f path/to/file.go` |
| Print a file's syntax tree | `	go run . -f path/to/file.go -tree` |

| Flag | Meaning |
|---|---|
| `-version` (or `--version`) | Print version and supported languages, then exit |
| `-d` | Repository directory to analyze |
| `-f` | Single file: print its symbols and calls |
| `-tree` | With `-f`: print the tree-sitter syntax tree |
| `-symbol` | Cut the sub-graph around this function. A suffix like `Mux::routeHTTP` works; ambiguous matches produce suggestions |
| `-depth` | Hops around `-symbol` (default 2). `0` means only the function itself |
| `-o` | Write the graph to a `.dot` or `.json` file |
| `-find` | List functions whose name contains this text, with call counts |
| `-hubs` | Onboarding view: most-called functions and entry-like functions |
| `-v` | List calls that could not be resolved, in three groups |
| `-skip` | Comma-separated folder names to skip, e.g. `_examples,testdata` |
| `-parser` | `auto` (default, by file extension), `treesitter` (C++ only) or `regex` (old parser, kept for comparison) |

Always skipped: `.git`, `build`, `venv`, `node_modules`, `vendor`, `testdata`, and Go `_test.go` files.

Symbol names look like `pkg::Type::Method` for Go and `Namespace::Class::method` for C++.

## Example: go-chi/chi

```
git clone --depth 1 https://github.com/go-chi/chi ../chi
go run . -d ../chi -skip _examples -symbol Mux::routeHTTP -depth 1
```

```
Files: 36 | Symbols: 222 | Edges: 130 | Unresolved calls: 499 | Time: 42ms
  chi::Mux::routeHTTP (mux.go:455)  ===>  chi::Context::RoutePattern (context.go:147)
  chi::Mux::routeHTTP (mux.go:455)  ===>  chi::Mux::MethodNotAllowedHandler (mux.go:421)
  chi::Mux::routeHTTP (mux.go:455)  ===>  chi::Mux::NotFoundHandler (mux.go:412)
```

The whole graph has 222 symbols and 130 resolved call edges. The one-hop neighbourhood contains four nodes: routeHTTP and the three functions it calls.

![routeHTTP neighbourhood](docs/chi-routeHTTP.png)

`-hubs` points at `Mux::handle` as the most-called function (called by 13 others). In chi, the
route-registration methods such as `Get` and `Delete` all end up there.

![Mux::handle callers](docs/chi-handle.png)

## How it works

```
repo folder -> walk files -> parse (tree-sitter) -> resolve calls -> build graph -> extract sub-graph -> output
```

1. **Walk:** find `.go`, `.cpp`, `.cc`, `.c`, `.h`, `.hpp` files while skipping configured folders.
2. **Parse:** a worker pool parses files concurrently. Each file yields symbols (with file and
   line) and function calls. A scope stack builds qualified names like `Engine::Physics::Initialize`.
3. **Resolve:** each call is matched to one known function definitions, or left unresolved. For Go, the
   parser records how a call was written (plain call, method on a known type, imported package,
   unknown receiver) and only links when the target can be determined. Local variable, parameter and
   receiver types are tracked within a function.
4. **Graph:** functions become nodes, and resolved calls become directed edges. Duplicate edges are merged.
5. **Sub-graph:** breadth-first search explores callers and callees around the selected function, up to -depth hops in each direction.
6. **Output:** terminal, DOT or JSON, sorted so repeated runs give the same output.

Design choice: a missing edge is better than a wrong edge. The -v flag helps inspect calls that could not be resolved:

- *Not defined in repo*: library, standard library, or builtin calls.
- *Ambiguous* (C++): the name is defined in several places.
- *Receiver type unknown*: the name exists in the repo, but the call is on a value whose type is not known.

The parser sits behind a small `Parser` interface. This allowed Go support to be added without changing the graph engine.

## Trying it on a real issue: go-chi/chi #1089

I used AST Codebase Mapper while investigating issue #1089, which concerned populating http.Request.Pattern correctly on Go 1.23+.

The issue description provided clues about the relevant routing code, so I first used a simple search to locate Mux::routeHTTP. I then used AST Codebase Mapper to extract its one-hop call graph, revealing its connections to Context::RoutePattern, MethodNotAllowedHandler, and NotFoundHandler without having to navigate the entire repository.

The eventual fix, merged in PR #1097, updated routeHTTP to set r.Pattern using rctx.RoutePattern().

What I learned: In this investigation, ordinary search was enough to locate the relevant function. AST Codebase Mapper helped me inspect its surrounding call relationships. This was one experiment, not proof that the tool can independently identify bugs or discover fixes.

## Known limits

- Struct fields and interfaces: Calls through struct fields (x.field.Method()) and interface values are not resolved.
- Function values: Passing a function as a value (for example, http.HandlerFunc(mx.routeHTTP)) is not treated as a call. Consequently, a function may show called by 0 even when it is used by the program.
- Unknown receiver types: When the receiver's type comes from another package and cannot be determined, the call is reported as receiver type unknown.
- C++ resolution: Call resolution is name-based. Overloaded functions can share the same graph node, and local variable types are not tracked.
- Package identification: Go symbols use package names rather than full import paths. As a result, multiple packages with the same name (for example, package main) can be merged into one node. Use -skip to exclude unrelated example folders.
- Hub ranking: Hub ranking is based on incoming call counts. Small utility functions may rank highly, so treat the results as navigation hints rather than definitive entry points.
- Timing: on one Windows laptop, warm runs on chi (36 files after `-skip _examples`) took
  roughly 40-65 ms. A first run after a rebuild can be slower (one 55-file run took about
  2.5 s). I have not benchmarked larger repositories yet.

## Tests

```
go test ./...
```

Tests cover the parsers (scopes, templates, constructors, operators, Go methods, local types,
imports), the resolver, the sub-graph search, `-find` and `-hubs`. Sample inputs are in
`test_project/`, `test_gaps/` and `test_go/`.

## Project layout

```
pkg/ast      parsers (C++, Go, legacy regex), resolver, symbol table
pkg/engine   repo analysis (worker pool), -find, -hubs
pkg/graph    graph, sub-graph search, DOT / JSON export
pkg/parser   #include file-dependency scan
prototype_py the first Python prototype (libclang)
```

## Roadmap

The next steps for AST Codebase Mapper are focused on making code exploration more accurate, useful, and accessible.

**Analysis**

- Track struct field types across files to resolve more calls through expressions such as x.field.Method().

- Improve C++ call resolution, including better handling of overloaded functions.

**Codebase exploration**

- Improve hub ranking to identify more useful starting points in unfamiliar repositories.

- Generate an onboarding report highlighting important functions and their relationships.

- Add an HTML-based graph viewer for interactive exploration.

**Developer assistance**

- Explore an optional -explain mode that describes a function's subgraph in plain language.
  
**Validation**

- Benchmark performance on larger and more diverse repositories.


## License

This project is licensed under the MIT License. See the LICENSE file for details.
