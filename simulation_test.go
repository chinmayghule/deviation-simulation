package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestBuildStructureDetectsSinglesPairsAndGroups(t *testing.T) {
	// Pair: people 0-1. Group of three: people 2-3-4 chained together. Person 5 is far away.
	frame := Frame{Time: 1, Positions: []float64{
		100, 100, 120, 100,
		300, 300, 340, 300, 380, 300,
		800, 700,
	}}
	structure := BuildStructure(frame, 6, 56)
	if structure.Summary.Singles != 1 || structure.Summary.Pairs != 1 || structure.Summary.Groups != 1 || structure.Summary.Largest != 3 {
		t.Fatalf("unexpected cluster counts: %+v", structure.Summary)
	}
	if len(structure.Summary.Clusters) != 3 {
		t.Fatalf("expected 3 clusters, got %d", len(structure.Summary.Clusters))
	}
	if structure.Summary.Clusters[0].Kind != "group" || len(structure.Summary.Clusters[0].Members) != 3 {
		t.Fatalf("largest cluster should be the group of three, got %+v", structure.Summary.Clusters[0])
	}
}

func TestDefaultSimulationContract(t *testing.T) {
	archive, err := ExecuteSimulation(DefaultSettings())
	if err != nil {
		t.Fatalf("default simulation failed: %v", err)
	}
	if archive.Format != ArchiveFormat || archive.SchemaVersion != ArchiveSchemaVersion {
		t.Fatalf("unexpected archive identity: %s v%d", archive.Format, archive.SchemaVersion)
	}
	if archive.Result == nil {
		t.Fatal("archive has no result")
	}
	if len(archive.InitialPeople) != 24 {
		t.Fatalf("expected 24 people, got %d", len(archive.InitialPeople))
	}
	if len(archive.Result.BaselineFrames) != 1201 || len(archive.Result.AlteredFrames) != 1201 {
		t.Fatalf("expected 1201 paired frames, got %d and %d", len(archive.Result.BaselineFrames), len(archive.Result.AlteredFrames))
	}
	if archive.Result.Summary.PlainLanguage.Headline == "" || len(archive.Result.Summary.PlainLanguage.Beats) != 6 {
		t.Fatalf("plain-language analysis is incomplete: %+v", archive.Result.Summary.PlainLanguage)
	}
	for name, structure := range map[string]StructureSummary{
		"baseline": archive.Result.Summary.BaselineStructure,
		"altered":  archive.Result.Summary.AlteredStructure,
	} {
		total := 0
		for _, cluster := range structure.Clusters {
			total += len(cluster.Members)
		}
		if total != 24 {
			t.Fatalf("%s clusters cover %d people, want 24", name, total)
		}
		if structure.Singles+structure.Pairs+structure.Groups != len(structure.Clusters) {
			t.Fatalf("%s cluster counts disagree with cluster list", name)
		}
	}
	baseStart := archive.Result.BaselineFrames[0]
	altStart := archive.Result.AlteredFrames[0]
	if !reflect.DeepEqual(baseStart.Positions, altStart.Positions) {
		t.Fatal("baseline and altered runs must start from identical positions")
	}
	if archive.Result.Summary.FinalStats.Mean <= 0 {
		t.Fatal("expected a nonzero final average gap")
	}
}

func TestSameSeedIsDeterministic(t *testing.T) {
	settings := DefaultSettings()
	settings.RecordFrames = false
	first, err := ExecuteSimulation(settings)
	if err != nil {
		t.Fatalf("first run failed: %v", err)
	}
	second, err := ExecuteSimulation(settings)
	if err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if !reflect.DeepEqual(first.Result.Summary, second.Result.Summary) {
		t.Fatal("same settings and seed should produce identical summaries")
	}
}

func TestValidationPointsToCrowdedField(t *testing.T) {
	settings := DefaultSettings()
	settings.WorldWidth = 560
	settings.WorldHeight = 360
	settings.AgentCount = 200
	_, err := ExecuteSimulation(settings)
	if err == nil {
		t.Fatal("expected validation error for overfull room")
	}
	var validation *ValidationError
	if !errors.As(err, &validation) || validation.Field != "agentCount" {
		t.Fatalf("expected agentCount validation error, got %v", err)
	}
}
