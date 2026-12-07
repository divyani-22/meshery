package design

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ghodss/yaml"
	"github.com/gofrs/uuid"
	"github.com/meshery/meshery/mesheryctl/pkg/utils"
	"github.com/meshery/schemas/models/v1beta1/component"
	"github.com/meshery/schemas/models/v1beta1/pattern"
)

func TestSaveEvaluatedDesign_YAMLPreservesMetadataAndStyles(t *testing.T) {
	_ = utils.SetupMeshkitLoggerTesting(t, false)
	id := uuid.Must(uuid.NewV4())
	compID := uuid.Must(uuid.NewV4())

	// Decode a realistic component JSON so AdditionalProperties in metadata
	// and styles are populated the exact same way EvaluationResponse unmarshals them.
	rawDesign := `{
		"id": "` + id.String() + `",
		"name": "eval-yaml-parity",
		"schemaVersion": "designs.meshery.io/v1beta1",
		"version": "0.0.1",
		"components": [
			{
				"id": "` + compID.String() + `",
				"schemaVersion": "components.meshery.io/v1beta1",
				"version": "v1.0.0",
				"displayName": "web-pod",
				"component": {
					"kind": "Pod",
					"version": "v1",
					"schema": ""
				},
				"metadata": {
					"genealogy": "parent",
					"isAnnotation": false,
					"customTag": "preserved"
				},
				"styles": {
					"primaryColor": "#00B39F",
					"shape": "circle",
					"position": {
						"x": 120,
						"y": 240
					}
				}
			}
		]
	}`

	var design pattern.PatternFile
	if err := json.Unmarshal([]byte(rawDesign), &design); err != nil {
		t.Fatalf("unmarshal test design: %v", err)
	}
	if len(design.Components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(design.Components))
	}
	// Sanity-check that component.ComponentDefinition is the v1beta1 type.
	var _ *component.ComponentDefinition = design.Components[0]

	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "out.json")
	yamlPath := filepath.Join(tmpDir, "out.yaml")
	defaultPath := filepath.Join(tmpDir, "out-default.yaml")

	if err := saveEvaluatedDesign(design, jsonPath, "json"); err != nil {
		t.Fatalf("saveEvaluatedDesign json: %v", err)
	}
	if err := saveEvaluatedDesign(design, yamlPath, "yaml"); err != nil {
		t.Fatalf("saveEvaluatedDesign yaml: %v", err)
	}
	if err := saveEvaluatedDesign(design, defaultPath, ""); err != nil {
		t.Fatalf("saveEvaluatedDesign default: %v", err)
	}

	jsonBytes, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read json output: %v", err)
	}
	yamlBytes, err := os.ReadFile(yamlPath)
	if err != nil {
		t.Fatalf("read yaml output: %v", err)
	}

	var fromJSON, fromYAML map[string]any
	if err := json.Unmarshal(jsonBytes, &fromJSON); err != nil {
		t.Fatalf("unmarshal json output: %v", err)
	}
	if err := yaml.Unmarshal(yamlBytes, &fromYAML); err != nil {
		t.Fatalf("unmarshal yaml output: %v", err)
	}

	jsonComps, ok := fromJSON["components"].([]any)
	if !ok || len(jsonComps) != 1 {
		t.Fatalf("unexpected json components: %#v", fromJSON["components"])
	}
	yamlComps, ok := fromYAML["components"].([]any)
	if !ok || len(yamlComps) != 1 {
		t.Fatalf("unexpected yaml components: %#v", fromYAML["components"])
	}

	jsonComp := jsonComps[0].(map[string]any)
	yamlComp := yamlComps[0].(map[string]any)

	jsonMeta, _ := jsonComp["metadata"].(map[string]any)
	yamlMeta, _ := yamlComp["metadata"].(map[string]any)
	if yamlMeta == nil || yamlMeta["customTag"] != "preserved" || yamlMeta["genealogy"] != "parent" {
		t.Fatalf("YAML output dropped metadata fields: got %#v, json had %#v", yamlMeta, jsonMeta)
	}

	jsonStyles, _ := jsonComp["styles"].(map[string]any)
	yamlStyles, _ := yamlComp["styles"].(map[string]any)
	if yamlStyles == nil || yamlStyles["primaryColor"] != "#00B39F" || yamlStyles["shape"] != "circle" {
		t.Fatalf("YAML output dropped styles fields: got %#v, json had %#v", yamlStyles, jsonStyles)
	}
}
