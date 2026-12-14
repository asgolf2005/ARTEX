package agent

import (
	"context"
	"encoding/json"
	"testing"

	actool "github.com/Autumn-27/norma/tool"
)

// Venice's grammar compiler rejects schemas carrying "triggers"; the decorator
// must drop it and keep the rest of the schema intact.
func TestDecorateToolStripsTriggers(t *testing.T) {
	schema := map[string]any{
		"name":        "demo",
		"description": "d",
		"parameters":  map[string]any{"type": "object"},
		"triggers":    []any{"a", "b"},
	}
	tool := actool.Build(actool.Spec{
		Name: "demo", Description: "d", Schema: schema,
		Run: func(context.Context, json.RawMessage, *actool.ToolContext) (actool.Result, error) {
			return actool.Text("ok"), nil
		},
	})
	out := DecorateTool(tool, "desc", tool.InputSchema()).InputSchema()
	if _, ok := out["triggers"]; ok {
		t.Fatalf("triggers survived decoration: %v", out)
	}
	for _, key := range []string{"name", "description", "parameters"} {
		if _, ok := out[key]; !ok {
			t.Fatalf("%s dropped from schema: %v", key, out)
		}
	}
}
