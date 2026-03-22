# AgentSpec Compiler

The compilation engine for [AgentSpec](https://github.com/agentspecx/agentspec). Compiles IntentLang (`.ias`) specifications into deployable artifacts — standalone Go binaries or framework-specific projects (CrewAI, LangGraph, LlamaIndex, LlamaStack).

## Installation

```bash
go install github.com/agentspecx/compiler/cmd/agentspec-compiler@latest
```

## Usage

```bash
# Compile to standalone binary
agentspec-compiler compile agent.ias

# Compile to CrewAI project
agentspec-compiler compile agent.ias --target crewai --output ./crewai-project

# Compile for specific platform
agentspec-compiler compile agent.ias --platform linux/amd64

# Show version
agentspec-compiler version
```

## Supported Targets

| Target | Output | Description |
|--------|--------|-------------|
| `standalone` | Go binary | Self-contained executable with embedded runtime |
| `crewai` | Python project | CrewAI framework project |
| `langgraph` | Python project | LangGraph framework project |
| `llamaindex` | Python project | LlamaIndex framework project |
| `llamastack` | Python project | LlamaStack framework project |

## Development

```bash
# Build
go build ./...

# Test
go test ./... -count=1

# Format check
gofmt -l .
```

## Architecture

This repo depends on [agentspecx/agentspec](https://github.com/agentspecx/agentspec) for:
- `pkg/parser` — IntentLang parser
- `pkg/ir` — Intermediate representation
- `pkg/ast` — Abstract syntax tree
- `pkg/validate` — Structural validation
- `pkg/imports` — Import resolution

## License

MIT
