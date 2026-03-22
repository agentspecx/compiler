// Package compiler provides compilation of IntentLang files to various targets.
// This file contains runtime type stubs used during compilation.
// These types mirror the core runtime types but are decoupled for independent building.
package compiler

import "github.com/agentspecx/agentspec/pkg/ir"

// RuntimeConfig holds configuration extracted from IR for compilation.
type RuntimeConfig struct {
	PackageName string
	Agents      []AgentConfig
	Port        int
	Verbose     bool
}

// AgentConfig holds per-agent configuration.
type AgentConfig struct {
	Name         string
	Model        string
	Prompt       string
	ConfigParams []ConfigParamDef
}

// ConfigParamDef describes a configurable parameter.
type ConfigParamDef struct {
	Name        string
	Type        string
	Description string
	Default     string
	HasDefault  bool
	Required    bool
	Secret      bool
}

// configFromIR extracts a RuntimeConfig from an IR document for compilation purposes.
func configFromIR(doc *ir.Document) *RuntimeConfig {
	config := &RuntimeConfig{
		PackageName: doc.Package.Name,
	}
	for _, r := range doc.Resources {
		if r.Kind == "Agent" {
			agent := AgentConfig{Name: r.Name}
			if m, ok := r.Attributes["model"].(string); ok {
				agent.Model = m
			}
			config.Agents = append(config.Agents, agent)
		}
	}
	return config
}
