package main

import (
	"time"
)

const (
	ArchiveFormat        = "one-change-two-outcomes"
	ArchiveSchemaVersion = 3
	GeneratorName        = "Society Observatory"
	GeneratorVersion     = "3.0.0"
)

type GeneratorInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Runtime string `json:"runtime"`
}

type BatchRunSummary struct {
	RunIndex int     `json:"runIndex"`
	Seed     int64   `json:"seed"`
	Summary  Summary `json:"summary"`
}

type LLMGuide struct {
	Purpose            string   `json:"purpose"`
	HowToRead          []string `json:"howToRead"`
	SuggestedQuestions []string `json:"suggestedQuestions"`
	Caveats            []string `json:"caveats"`
}

type Archive struct {
	Format           string            `json:"format"`
	SchemaVersion    int               `json:"schemaVersion"`
	CreatedAt        string            `json:"createdAt"`
	Generator        GeneratorInfo     `json:"generator"`
	Settings         RunSettings       `json:"settings"`
	InitialPeople    []Person          `json:"initialPeople"`
	Result           *Result           `json:"result"`
	BatchSummaries   []BatchRunSummary `json:"batchSummaries"`
	BatchAggregate   BatchAggregate    `json:"batchAggregate"`
	SelectedRunIndex int               `json:"selectedRunIndex"`
	LLMGuide         LLMGuide          `json:"llmGuide"`
	DataDictionary   map[string]string `json:"dataDictionary"`
}

func defaultLLMGuide() LLMGuide {
	return LLMGuide{
		Purpose: "This archive contains a reproducible paired experiment in a tiny artificial society. The same starting room was simulated twice: one baseline run and one changed run where a single person's course was rotated by a very small amount at a chosen time. Use the archive to explain what changed, how the change spread, and which collective outcomes stayed stable.",
		HowToRead: []string{
			"Start with result.summary.plainLanguage for a ready-to-read explanation, then inspect result.summary for structured evidence.",
			"People are numbered from 1 in prose (Person 01) and from 0 in data (personIndex 0). A proximity link exists when two people are within settings.proximityRadius pixels at the same stored frame.",
			"Clusters are computed automatically at every stored frame from proximity links. A connected cluster of 1 person is 'single', 2 people is 'pair', and 3 or more is 'group'.",
			"Compared with the baseline, 'gained' links appear in the changed run and 'lost' links disappear. peopleWithChangedGroup counts people whose completed cluster membership differs at the final frame.",
			"result.baselineFrames[i] and result.alteredFrames[i] are aligned by sample time. Frames are omitted when settings.recordFrames is false; summary data is still present.",
			"batchSummaries contains one summary per starting seed. result holds the full timeline for the first seed in the batch.",
		},
		SuggestedQuestions: []string{
			"Explain this result to a curious ten-year-old without using technical terms.",
			"Which people changed cluster, and where did the chosen person end up compared with the baseline?",
			"Did the tiny turn alter who stood together while leaving the overall amount of activity stable? Cite fields.",
			"Was the effect immediate or did it travel through later meetings? Name the earliest measurable ripple and the first direct contact.",
			"Across the batch, does meeting more people reliably produce a larger final shift? What does the correlation suggest and what are its limits?",
		},
		Caveats: []string{
			"This is a deliberately simple model with equal-mass circular bodies, elastic meetings, and wall reflections. It is not a validated model of real societies.",
			"Being 'near' someone is purely geometric. A 'couple' or 'group' is a proximity cluster, not a claim about affection or intent.",
			"Batch correlations describe only the seeds in this archive. Do not present them as general laws.",
			"Plain-language fields are interpretations of the structured numbers in this same archive; prefer the structured fields when checking exact claims.",
		},
	}
}

func defaultDataDictionary() map[string]string {
	return map[string]string{
		"format":                                              "Archive identifier, always 'one-change-two-outcomes'.",
		"schemaVersion":                                       "Archive schema version. Version 3 adds world size, automatic clusters, plain-language analysis, batch aggregate, and LLM guidance.",
		"createdAt":                                           "UTC time when the server generated this archive (RFC 3339).",
		"generator.name":                                      "Name of the program that produced this archive.",
		"generator.version":                                   "Version of the generator.",
		"generator.runtime":                                   "Language/runtime that executed the simulation ('go').",
		"settings.agentCount":                                 "Number of people in the room.",
		"settings.worldWidth":                                 "Width of the rectangular world in simulation pixels.",
		"settings.worldHeight":                                "Height of the rectangular world in simulation pixels.",
		"settings.duration":                                   "Simulated seconds observed in each run.",
		"settings.interventionTime":                           "Requested time in simulated seconds when the changed run's one course rotation happens.",
		"settings.personIndex":                                "Zero-based index of the chosen person. Prose calls index 0 'Person 01'.",
		"settings.angleDegrees":                               "Degrees by which the chosen person's velocity direction is rotated. Speed is preserved.",
		"settings.proximityRadius":                            "Two people are linked when the distance between their centres is at most this many simulation pixels.",
		"settings.seed":                                       "Base deterministic random seed for the starting arrangement.",
		"settings.batchCount":                                 "Number of consecutive seeds run (base seed, base seed + 1, ...).",
		"settings.recordFrames":                               "Whether full sampled timelines are included. False gives a summary-only response to keep LLM payloads small.",
		"initialPeople[]":                                     "Starting state for the first seed: id, x, y, vx, vy, radius, color. Both runs start from these identical values.",
		"result.seed":                                         "Seed of the full timeline stored in result.",
		"result.actualInterventionTime":                       "Time actually used after rounding interventionTime to whole simulation steps.",
		"result.baselineFrames[]":                             "Untouched run sampled timeline. Each frame has time in simulated seconds and flat positions [x0,y0,x1,y1,...] in simulation pixels.",
		"result.alteredFrames[]":                              "Changed run sampled timeline, aligned with baselineFrames by index and time. Same frame shape as baselineFrames.",
		"result.divergence[]":                                 "Per-sample distance between the two runs' positions: mean and maximum gap in pixels, and how many people are at least one body-width apart.",
		"result.summary.finalStats.mean":                      "Average final gap in pixels between each person's baseline and altered positions.",
		"result.summary.finalStats.maximum":                   "Largest final gap in pixels for any one person.",
		"result.summary.baselineStructure":                    "Automatic final-frame cluster detection for the baseline: singles, pairs, groups (size >= 3), largest, components (zero-based members), and detailed clusters (kind, members, centroid, bounds).",
		"result.summary.alteredStructure":                     "Automatic final-frame cluster detection for the changed run, same shape as baselineStructure.",
		"result.summary.relationships.gained":                 "Proximity links present at the final frame of the changed run but not the baseline. Each entry is [firstIndex, secondIndex].",
		"result.summary.relationships.lost":                   "Proximity links present at the final baseline frame but absent from the changed run. Each entry is [firstIndex, secondIndex].",
		"result.summary.relationships.peopleWithChangedGroup": "Number of people whose cluster membership signature differs between final baseline and final altered frames.",
		"result.summary.relationships.survivedPairs":          "Old couples (size 2) that remain the exact same members at the final frame.",
		"result.summary.relationships.survivedGroups":         "Old groups (size >= 3) that remain the exact same members at the final frame.",
		"result.summary.baselineCollisions":                   "Total direct meetings (elastic contact events) in the baseline run. Wall bounces are counted separately.",
		"result.summary.alteredCollisions":                    "Total direct meetings in the changed run.",
		"result.summary.baselineEnergy":                       "Total kinetic energy at the end of the baseline run (proportional to sum of squared speeds).",
		"result.summary.energyDifferencePercent":              "Absolute percent difference in final total kinetic energy between runs.",
		"result.summary.peakMean":                             "Largest mean positional gap over the sampled timeline and the time it occurred.",
		"result.summary.firstDetectableTime":                  "First sample time when mean positional gap exceeds 0.01 px, or null if it never did.",
		"result.summary.firstPersonDivergence":                "Per-person first sample time when that person's positional gap exceeds 0.01 px, or null.",
		"result.summary.interventionContacts":                 "Direct meetings involving the chosen person at or after the actual intervention time: count, unique partner indices, and first contact (time, partnerId).",
		"result.summary.plainLanguage":                        "Server-written plain-language interpretation: headline, lede, chosenPerson story, story beats, optional batchStory, caveat.",
		"batchSummaries[]":                                    "One run-index, seed, and full summary (without frames) per seed in the batch. The first entry corresponds to result.",
		"batchAggregate":                                      "Descriptive batch statistics: mean/median final displacement, counts of runs with relationship/group changes, mean post-intervention contacts, and correlation between contact count and final mean displacement.",
		"llmGuide":                                            "Purpose, reading instructions, suggested questions, and caveats intended for an LLM or new analyst.",
		"dataDictionary":                                      "This field-by-field reference.",
	}
}

func BuildArchive(settings RunSettings, initial []Person, result *Result, batchSummaries []BatchRunSummary, aggregate BatchAggregate) *Archive {
	if batchSummaries == nil {
		batchSummaries = []BatchRunSummary{}
	}
	if initial == nil {
		initial = []Person{}
	}
	return &Archive{
		Format:           ArchiveFormat,
		SchemaVersion:    ArchiveSchemaVersion,
		CreatedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		Generator:        GeneratorInfo{Name: GeneratorName, Version: GeneratorVersion, Runtime: "go"},
		Settings:         settings,
		InitialPeople:    initial,
		Result:           result,
		BatchSummaries:   batchSummaries,
		BatchAggregate:   aggregate,
		SelectedRunIndex: 0,
		LLMGuide:         defaultLLMGuide(),
		DataDictionary:   defaultDataDictionary(),
	}
}
