# dua

A compact Luau-inspired implementation in Go.

## What is implemented

This is a **small Luau-like VM/compiler prototype**, not a full Luau replacement. It includes:

- Lexer + parser for a subset (`local`, assignment, arithmetic, `if/then/else/end`, `print`)
- Register-based bytecode compiler
- VM executor
- A few optimization passes inspired by Luau/JIT pipelines:
  - constant folding on AST expressions
  - constant pool deduplication
  - peephole optimization (`MOVE r,r` elimination)

## Run

```bash
go run ./cmd/luaugo "local x = 1 + 2 * 3; if x > 5 then print(x) else print(0) end"
```

## Next steps toward parity with Luau optimizations

- lexical scopes/upvalues and closures
- function calls and fastcall lowering
- inline caches for table/global lookups with invalidation
- dead-code elimination and copy-prop on SSA IR
- bytecode specialization/superinstructions
- optional baseline JIT backend
