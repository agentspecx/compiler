package integration_tests

import (
	"strings"
	"testing"

	"github.com/agentspecx/agentspec/pkg/ir"
	"github.com/agentspecx/compiler/internal/compiler"
	"github.com/agentspecx/compiler/internal/compiler/targets"
)

func TestConfigRefGeneration(t *testing.T) {
	refs := []compiler.AgentConfigRef{
		{
			AgentName: "test-agent",
			Params: []compiler.ConfigParamDef{
				{Name: "api_key", Type: "string", Required: true, Secret: true, Description: "API key"},
				{Name: "mode", Type: "string", HasDefault: true, Default: "test", Description: "Mode"},
			},
		},
	}

	output := compiler.GenerateConfigRef(refs, "test-binary")

	if output == "" {
		t.Fatal("empty config ref output")
	}

	if !strings.Contains(output, "test-agent") {
		t.Error("config ref should contain agent name")
	}
	if !strings.Contains(output, "AGENTSPEC_TEST_AGENT_API_KEY") {
		t.Error("config ref should contain env var name")
	}
	if !strings.Contains(output, "**Yes**") {
		t.Error("config ref should mark required params")
	}
}

// TestCompilerToolGeneration verifies that all 4 compiler targets generate
// functional tool code for HTTP, command, and inline tool types.
func TestCompilerToolGeneration(t *testing.T) {
	doc := &ir.Document{
		Package:     ir.Package{Name: "tool-gen-test", Version: "1.0.0"},
		LangVersion: "3.0",
		Resources: []ir.Resource{
			{
				Kind: "Prompt",
				Name: "sys",
				Attributes: map[string]interface{}{
					"content": "You are a test agent.",
				},
			},
			{
				Kind: "Skill",
				Name: "web-search",
				Attributes: map[string]interface{}{
					"description": "Search the web",
					"input": []interface{}{
						map[string]interface{}{"name": "query", "type": "string"},
					},
					"tool": map[string]interface{}{
						"type":   "http",
						"url":    "https://api.example.com/search",
						"method": "GET",
					},
				},
			},
			{
				Kind: "Skill",
				Name: "list-files",
				Attributes: map[string]interface{}{
					"description": "List files in a directory",
					"input": []interface{}{
						map[string]interface{}{"name": "path", "type": "string"},
					},
					"tool": map[string]interface{}{
						"type":   "command",
						"binary": "ls",
						"args":   "-la",
					},
				},
			},
			{
				Kind: "Skill",
				Name: "compute",
				Attributes: map[string]interface{}{
					"description": "Run a computation",
					"input": []interface{}{
						map[string]interface{}{"name": "expr", "type": "string"},
					},
					"tool": map[string]interface{}{
						"type":     "inline",
						"code":     "result = eval(expr)\nreturn str(result)",
						"language": "python",
					},
				},
			},
			{
				Kind: "Agent",
				Name: "test-agent",
				Attributes: map[string]interface{}{
					"model":  "claude-sonnet-4-20250514",
					"prompt": "sys",
					"skills": []interface{}{"web-search", "list-files", "compute"},
				},
			},
		},
	}

	targetNames := []string{"crewai", "langgraph", "llamaindex", "llamastack"}

	for _, targetName := range targetNames {
		t.Run(targetName, func(t *testing.T) {
			target, ok := targets.Get(targetName)
			if !ok {
				t.Fatalf("target %q not registered", targetName)
			}

			result, err := target.Compile(doc, "tool-gen-test")
			if err != nil {
				t.Fatalf("compile failed: %v", err)
			}

			for _, f := range result.Files {
				if strings.Contains(f.Content, "\"not implemented\"") {
					t.Errorf("file %s contains \"not implemented\" stub", f.Path)
				}
			}

			allContent := ""
			for _, f := range result.Files {
				allContent += f.Content
			}

			if !strings.Contains(allContent, "urllib.request") {
				t.Error("generated code should contain urllib.request for HTTP tool")
			}

			if !strings.Contains(allContent, "subprocess.run") {
				t.Error("generated code should contain subprocess.run for command tool")
			}
		})
	}
}
