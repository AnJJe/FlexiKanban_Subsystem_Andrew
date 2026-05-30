package db

import (
	"testing"
)

func TestDeriveSignalsFromTextsDetectsDWH(t *testing.T) {
	t.Parallel()

	signals := deriveSignalsFromTexts([]string{
		"Build ETL pipeline for data warehouse",
		"Нужна витрина данных для BI отчетов",
	})
	if len(signals) == 0 {
		t.Fatal("expected non-empty signals")
	}
	if signals[0] != "analytics" && signals[0] != "dwh" {
		t.Fatalf("unexpected first signal: %v", signals)
	}

	foundDWH := false
	for _, signal := range signals {
		if signal == "dwh" {
			foundDWH = true
			break
		}
	}
	if !foundDWH {
		t.Fatalf("expected dwh signal, got %v", signals)
	}
}

func TestBuildProjectFeaturesIncludesArchitectureSignals(t *testing.T) {
	t.Parallel()

	features := buildProjectFeatures(projectFeatureSummary{
		boardCount:              2,
		taskCount:               5,
		doneTaskCount:           3,
		openTaskCount:           2,
		memberCount:             4,
		architectureLayers:      []string{"analytics", "dwh"},
		architectureSourceTypes: []string{"task_description"},
		derivedSignals:          []string{"dwh"},
	})

	foundLayers := false
	for _, feature := range features {
		if feature.name == "architecture_layers" {
			foundLayers = true
			break
		}
	}
	if !foundLayers {
		t.Fatalf("expected architecture_layers feature in %+v", features)
	}
}
