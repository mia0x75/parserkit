# parserkit

`parserkit` provides syntax-only building blocks shared by SQL dialect parsers. It does not parse SQL, infer types, or resolve names.

The library includes shared AST contracts and base types, byte spans, token and identifier data, diagnostics, and SQL restoration helpers.

## Install

```sh
go get github.com/mia0x75/parserkit
```

Requires Go 1.27.3 or later.

## Example

```go
package main

import (
	"fmt"

	"github.com/mia0x75/parserkit/ast"
	"github.com/mia0x75/parserkit/lex"
	"github.com/mia0x75/parserkit/loc"
)

func main() {
	name := ast.QualifiedName{Parts: []ast.Ident{
		{Name: "users", Raw: "`users`", Quote: lex.QuoteBacktick, Span: loc.Span{Start: 0, End: 7}},
		{Name: "id", Span: loc.Span{Start: 8, End: 10}},
	}}
	fmt.Println(name.Parts[0].Name, name.Parts[1].Name)
}
```

Dialect parsers implement the shared node interfaces and keep grammar rules, type metadata, traversal, and SQL restoration behavior on their concrete nodes.

`ast.InsertSourceOf` in this working tree borrows the VALUES rows, query, SET
assignments or explicit DEFAULT VALUES marker from a compatible dialect node.
It checks the source choice only. The borrowed slices share storage with the AST.
This helper is unavailable in v0.2.1.

## Development

```sh
make verify
```

This builds the module, runs tests and race checks, runs `go vet` and lint, and verifies the yacc span generator.

## Traversal

`walk` defines `Hooks`, `Continue`, `Skip`, `Stop` and the errors shared by
the dialect walkers. Use the originating dialect's `walk` package for parsed
trees, including shared roots that contain dialect expressions. The parserkit
walker only handles shared nodes. Depth starts at 1 and is limited to 128.
`Rewrite` writes children in place, returns the resulting root and does not
roll back earlier changes on error. Use a separate tree for atomic changes.

## License

MIT + NO CLAUDE License (MITNC-1.0). See [LICENSE](LICENSE).
