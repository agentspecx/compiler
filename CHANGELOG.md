# Changelog

## v0.1.0 — Initial Release

- Extracted compiler from `agentspecx/agentspec` monorepo
- Standalone `agentspec-compiler` binary with `compile` and `version` commands
- Framework compilation targets: CrewAI, LangGraph, LlamaIndex, LlamaStack
- Standalone Go binary compilation with cross-platform support
- Feature gap analysis between IntentLang specs and target frameworks
- Safe zone preservation for user code across recompilations
- Configuration reference generation (markdown)
- WASM plugin sandbox support
