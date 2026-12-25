package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return e.Field + ": " + e.Message
}

// SimRequest is the flat, LLM-friendly request body. Omitted fields use defaults.
type SimRequest struct {
	AgentCount       *int     `json:"agentCount,omitempty"`
	WorldWidth       *float64 `json:"worldWidth,omitempty"`
	WorldHeight      *float64 `json:"worldHeight,omitempty"`
	Duration         *float64 `json:"duration,omitempty"`
	InterventionTime *float64 `json:"interventionTime,omitempty"`
	PersonIndex      *int     `json:"personIndex,omitempty"`
	AngleDegrees     *float64 `json:"angleDegrees,omitempty"`
	ProximityRadius  *float64 `json:"proximityRadius,omitempty"`
	Seed             *int64   `json:"seed,omitempty"`
	BatchCount       *int     `json:"batchCount,omitempty"`
	RecordFrames     *bool    `json:"recordFrames,omitempty"`
}

func (req SimRequest) Resolve() RunSettings {
	settings := DefaultSettings()
	if req.AgentCount != nil {
		settings.AgentCount = *req.AgentCount
	}
	if req.WorldWidth != nil {
		settings.WorldWidth = *req.WorldWidth
	}
	if req.WorldHeight != nil {
		settings.WorldHeight = *req.WorldHeight
	}
	if req.Duration != nil {
		settings.Duration = *req.Duration
	}
	if req.InterventionTime != nil {
		settings.InterventionTime = *req.InterventionTime
	}
	if req.PersonIndex != nil {
		settings.PersonIndex = *req.PersonIndex
	}
	if req.AngleDegrees != nil {
		settings.AngleDegrees = *req.AngleDegrees
	}
	if req.ProximityRadius != nil {
		settings.ProximityRadius = *req.ProximityRadius
	}
	if req.Seed != nil {
		settings.Seed = *req.Seed
	}
	if req.BatchCount != nil {
		settings.BatchCount = *req.BatchCount
	}
	if req.RecordFrames != nil {
		settings.RecordFrames = *req.RecordFrames
	}
	return settings
}

func ValidateSettings(s RunSettings) error {
	if math.IsNaN(s.WorldWidth) || math.IsInf(s.WorldWidth, 0) || s.WorldWidth < MinWorldWidth || s.WorldWidth > MaxWorldWidth {
		return &ValidationError{Field: "worldWidth", Message: fmt.Sprintf("must be between %.0f and %.0f simulation pixels", MinWorldWidth, MaxWorldWidth)}
	}
	if math.IsNaN(s.WorldHeight) || math.IsInf(s.WorldHeight, 0) || s.WorldHeight < MinWorldHeight || s.WorldHeight > MaxWorldHeight {
		return &ValidationError{Field: "worldHeight", Message: fmt.Sprintf("must be between %.0f and %.0f simulation pixels", MinWorldHeight, MaxWorldHeight)}
	}
	maxAgents := MaxAgentsForWorld(s.WorldWidth, s.WorldHeight)
	if s.AgentCount < MinAgents || s.AgentCount > MaxAgentsHard {
		return &ValidationError{Field: "agentCount", Message: fmt.Sprintf("must be between %d and %d", MinAgents, MaxAgentsHard)}
	}
	if s.AgentCount > maxAgents {
		return &ValidationError{Field: "agentCount", Message: fmt.Sprintf("is %d, but a %.0f x %.0f world holds at most %d people comfortably. Increase the world size or lower agentCount.", s.AgentCount, s.WorldWidth, s.WorldHeight, maxAgents)}
	}
	if math.IsNaN(s.Duration) || s.Duration < MinDuration || s.Duration > MaxDuration {
		return &ValidationError{Field: "duration", Message: fmt.Sprintf("must be between %.0f and %.0f simulated seconds", MinDuration, MaxDuration)}
	}
	if math.IsNaN(s.InterventionTime) || s.InterventionTime < 0 || s.InterventionTime >= s.Duration {
		return &ValidationError{Field: "interventionTime", Message: fmt.Sprintf("must be at least 0 and less than duration (%.2f seconds)", s.Duration)}
	}
	if s.PersonIndex < 0 || s.PersonIndex >= s.AgentCount {
		return &ValidationError{Field: "personIndex", Message: fmt.Sprintf("must be between 0 and %d for %d people", s.AgentCount-1, s.AgentCount)}
	}
	if math.IsNaN(s.AngleDegrees) || s.AngleDegrees < -180 || s.AngleDegrees > 180 {
		return &ValidationError{Field: "angleDegrees", Message: "must be between -180 and 180 degrees"}
	}
	if math.IsNaN(s.ProximityRadius) || s.ProximityRadius < MinProximity || s.ProximityRadius > MaxProximity {
		return &ValidationError{Field: "proximityRadius", Message: fmt.Sprintf("must be between %.0f and %.0f simulation pixels", MinProximity, MaxProximity)}
	}
	if s.Seed < 1 || s.Seed > 2147483647 {
		return &ValidationError{Field: "seed", Message: "must be a whole number between 1 and 2147483647"}
	}
	if s.BatchCount < 1 || s.BatchCount > MaxBatchCount {
		return &ValidationError{Field: "batchCount", Message: fmt.Sprintf("must be between 1 and %d", MaxBatchCount)}
	}
	return nil
}

type runOutcome struct {
	index   int
	seed    int64
	initial []Person
	result  *Result
	err     error
}

// ExecuteSimulation validates settings, runs one or more paired experiments,
// and returns a self-describing schema v3 archive.
func ExecuteSimulation(settings RunSettings) (*Archive, error) {
	if err := ValidateSettings(settings); err != nil {
		return nil, err
	}
	outcomes := make([]runOutcome, settings.BatchCount)
	workers := runtime.GOMAXPROCS(0)
	if workers > 4 {
		workers = 4
	}
	if workers < 1 {
		workers = 1
	}
	if workers > settings.BatchCount {
		workers = settings.BatchCount
	}
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for index := 0; index < settings.BatchCount; index++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			runSeed := settings.Seed + int64(index)
			runSettings := settings
			runSettings.Seed = runSeed
			runSettings.BatchCount = 1
			recordFrames := settings.RecordFrames && index == 0
			runSettings.RecordFrames = recordFrames
			initial := CreateInitialPeople(settings.AgentCount, settings.WorldWidth, settings.WorldHeight, uint32(runSeed))
			result, err := RunExperiment(runSettings, initial, recordFrames)
			outcomes[index] = runOutcome{index: index, seed: runSeed, initial: initial, result: result, err: err}
		}(index)
	}
	wg.Wait()
	for _, outcome := range outcomes {
		if outcome.err != nil {
			return nil, outcome.err
		}
	}
	first := outcomes[0]
	batchSummaries := make([]BatchRunSummary, 0, len(outcomes))
	summaries := make([]Summary, 0, len(outcomes))
	for _, outcome := range outcomes {
		batchSummaries = append(batchSummaries, BatchRunSummary{
			RunIndex: outcome.index,
			Seed:     outcome.seed,
			Summary:  outcome.result.Summary,
		})
		summaries = append(summaries, outcome.result.Summary)
	}
	aggregate := BuildBatchAggregate(summaries)
	if len(summaries) > 1 {
		story := BuildBatchStory(aggregate, summaries, settings.PersonIndex)
		first.result.Summary.PlainLanguage.BatchStory = story
		batchSummaries[0].Summary.PlainLanguage.BatchStory = story
	}
	return BuildArchive(settings, first.initial, first.result, batchSummaries, aggregate), nil
}

func decodePOSTRequest(r *http.Request) (SimRequest, error) {
	var req SimRequest
	body := http.MaxBytesReader(nil, r.Body, 1<<20)
	defer body.Close()
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		if errors.Is(err, io.EOF) {
			return req, nil
		}
		return req, &ValidationError{Message: "invalid JSON body: " + err.Error()}
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return req, &ValidationError{Message: "request body must contain a single JSON object"}
	}
	return req, nil
}

func parseGETRequest(query url.Values) (SimRequest, error) {
	var req SimRequest
	allowed := map[string]bool{
		"agentCount": true, "worldWidth": true, "worldHeight": true, "duration": true,
		"interventionTime": true, "personIndex": true, "angleDegrees": true,
		"proximityRadius": true, "seed": true, "batchCount": true, "recordFrames": true,
	}
	for key := range query {
		if !allowed[key] {
			return req, &ValidationError{Field: key, Message: "unknown query parameter"}
		}
	}
	getFloat := func(key string) (*float64, error) {
		if !query.Has(key) {
			return nil, nil
		}
		value, err := strconv.ParseFloat(query.Get(key), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, &ValidationError{Field: key, Message: "must be a finite number"}
		}
		return &value, nil
	}
	getInt := func(key string) (*int, error) {
		if !query.Has(key) {
			return nil, nil
		}
		value, err := strconv.ParseInt(query.Get(key), 10, 64)
		if err != nil {
			return nil, &ValidationError{Field: key, Message: "must be a whole number"}
		}
		converted := int(value)
		return &converted, nil
	}
	var err error
	if req.AgentCount, err = getInt("agentCount"); err != nil {
		return req, err
	}
	if req.WorldWidth, err = getFloat("worldWidth"); err != nil {
		return req, err
	}
	if req.WorldHeight, err = getFloat("worldHeight"); err != nil {
		return req, err
	}
	if req.Duration, err = getFloat("duration"); err != nil {
		return req, err
	}
	if req.InterventionTime, err = getFloat("interventionTime"); err != nil {
		return req, err
	}
	if req.PersonIndex, err = getInt("personIndex"); err != nil {
		return req, err
	}
	if req.AngleDegrees, err = getFloat("angleDegrees"); err != nil {
		return req, err
	}
	if req.ProximityRadius, err = getFloat("proximityRadius"); err != nil {
		return req, err
	}
	if query.Has("seed") {
		seed, err := strconv.ParseInt(query.Get("seed"), 10, 64)
		if err != nil {
			return req, &ValidationError{Field: "seed", Message: "must be a whole number"}
		}
		req.Seed = &seed
	}
	if req.BatchCount, err = getInt("batchCount"); err != nil {
		return req, err
	}
	if query.Has("recordFrames") {
		value, err := strconv.ParseBool(query.Get("recordFrames"))
		if err != nil {
			return req, &ValidationError{Field: "recordFrames", Message: "must be true or false"}
		}
		req.RecordFrames = &value
	}
	return req, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
}

func writeAPIError(w http.ResponseWriter, status int, err error) {
	field := ""
	message := err.Error()
	var validation *ValidationError
	if errors.As(err, &validation) {
		field = validation.Field
		message = validation.Message
	}
	payload := map[string]any{
		"error": map[string]any{
			"code":    "invalid_request",
			"message": message,
		},
	}
	if field != "" {
		payload["error"].(map[string]any)["field"] = field
	}
	writeJSON(w, status, payload)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"service": GeneratorName,
		"version": GeneratorVersion,
		"status":  "ready",
	})
}

type WorldPreset struct {
	Size            int     `json:"size"`
	Name            string  `json:"name"`
	Width           float64 `json:"width"`
	Height          float64 `json:"height"`
	SuggestedAgents int     `json:"suggestedAgents"`
	Description     string  `json:"description"`
}

var WorldPresets = []WorldPreset{
	{Size: 1, Name: "Small", Width: 560, Height: 360, SuggestedAgents: 16, Description: "A cosy room for quick experiments."},
	{Size: 2, Name: "Medium", Width: 720, Height: 440, SuggestedAgents: 24, Description: "The default room from the original experiment."},
	{Size: 3, Name: "Large", Width: 960, Height: 600, SuggestedAgents: 40, Description: "More people and more space for wider ripples."},
	{Size: 4, Name: "Very large", Width: 1200, Height: 760, SuggestedAgents: 64, Description: "A broad hall for seeing many groups at once."},
	{Size: 5, Name: "Humongous", Width: 1500, Height: 900, SuggestedAgents: 100, Description: "The biggest built-in room. Use a shorter duration if a run feels heavy."},
}

func handleMeta(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"service":      GeneratorName,
		"version":      GeneratorVersion,
		"defaults":     DefaultSettings(),
		"worldPresets": WorldPresets,
		"limits": map[string]any{
			"agentCount":       map[string]any{"min": MinAgents, "max": MaxAgentsHard, "rule": "also limited by floor(worldWidth * worldHeight / 6500), clamped to 6..200"},
			"worldWidth":       map[string]any{"min": MinWorldWidth, "max": MaxWorldWidth},
			"worldHeight":      map[string]any{"min": MinWorldHeight, "max": MaxWorldHeight},
			"duration":         map[string]any{"min": MinDuration, "max": MaxDuration},
			"interventionTime": map[string]any{"min": 0, "max": "less than duration"},
			"personIndex":      map[string]any{"min": 0, "max": "agentCount - 1", "note": "zero-based; Person 01 is index 0"},
			"angleDegrees":     map[string]any{"min": -180, "max": 180},
			"proximityRadius":  map[string]any{"min": MinProximity, "max": MaxProximity},
			"seed":             map[string]any{"min": 1, "max": 2147483647},
			"batchCount":       map[string]any{"min": 1, "max": MaxBatchCount},
		},
		"clusterRules": map[string]string{
			"link":     "Two people are connected when the distance between their centres is at most proximityRadius at a stored frame.",
			"single":   "A connected cluster of 1 person.",
			"pair":     "A connected cluster of 2 people.",
			"group":    "A connected cluster of 3 or more people.",
			"survived": "A baseline pair/group survives only if the exact same set of people is a cluster again at the final frame.",
		},
		"archive": map[string]any{"format": ArchiveFormat, "schemaVersion": ArchiveSchemaVersion},
		"endpoints": map[string]string{
			"GET /api/health":    "Readiness check.",
			"GET /api/meta":      "Defaults, limits, world presets, cluster rules, and endpoint summary.",
			"GET /openapi.json":  "OpenAPI 3.0 description for API clients.",
			"POST /api/simulate": "Run a paired experiment (or a batch) and return a schema v3 archive. Send a flat JSON object; omitted fields use defaults.",
			"GET /api/simulate":  "Same as POST using query parameters; useful for quick curl/browser checks.",
			"GET /":              "The Society Observatory web interface.",
		},
	})
}

func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return false
	}
	if r.Method != method {
		w.Header().Set("Allow", method)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"error": map[string]any{"code": "method_not_allowed", "message": "use " + method},
		})
		return false
	}
	return true
}

func handleSimulate(w http.ResponseWriter, r *http.Request) {
	var req SimRequest
	var err error
	switch r.Method {
	case http.MethodGet:
		req, err = parseGETRequest(r.URL.Query())
	case http.MethodPost:
		req, err = decodePOSTRequest(r)
	case http.MethodOptions:
		w.WriteHeader(http.StatusNoContent)
		return
	default:
		w.Header().Set("Allow", "GET, POST, OPTIONS")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"error": map[string]any{"code": "method_not_allowed", "message": "use GET or POST"},
		})
		return
	}
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err)
		return
	}
	settings := req.Resolve()
	archive, err := ExecuteSimulation(settings)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, archive)
}

func openAPIDocument() map[string]any {
	numberOrInt := map[string]any{"type": "number"}
	object := map[string]any{"type": "object"}
	simRequestSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"agentCount":       map[string]any{"type": "integer", "default": DefaultAgentCount, "minimum": MinAgents, "maximum": MaxAgentsHard},
			"worldWidth":       map[string]any{"type": "number", "default": DefaultWorldWidth, "minimum": MinWorldWidth, "maximum": MaxWorldWidth},
			"worldHeight":      map[string]any{"type": "number", "default": DefaultWorldHeight, "minimum": MinWorldHeight, "maximum": MaxWorldHeight},
			"duration":         map[string]any{"type": "number", "default": DefaultDuration, "minimum": MinDuration, "maximum": MaxDuration},
			"interventionTime": map[string]any{"type": "number", "default": DefaultIntervention, "minimum": 0},
			"personIndex":      map[string]any{"type": "integer", "default": DefaultPersonIndex, "minimum": 0, "description": "Zero-based index of the chosen person."},
			"angleDegrees":     map[string]any{"type": "number", "default": DefaultAngleDegrees, "minimum": -180, "maximum": 180},
			"proximityRadius":  map[string]any{"type": "number", "default": DefaultProximity, "minimum": MinProximity, "maximum": MaxProximity},
			"seed":             map[string]any{"type": "integer", "default": DefaultSeed, "minimum": 1},
			"batchCount":       map[string]any{"type": "integer", "default": DefaultBatchCount, "minimum": 1, "maximum": MaxBatchCount},
			"recordFrames":     map[string]any{"type": "boolean", "default": true, "description": "Set false to return summary-only results (much smaller for LLM analysis)."},
		},
		"additionalProperties": false,
	}
	queryParams := []map[string]any{}
	for _, name := range []string{"agentCount", "worldWidth", "worldHeight", "duration", "interventionTime", "personIndex", "angleDegrees", "proximityRadius", "seed", "batchCount", "recordFrames"} {
		prop := simRequestSchema["properties"].(map[string]any)[name].(map[string]any)
		param := map[string]any{"name": name, "in": "query", "required": false, "schema": map[string]any{"type": prop["type"]}}
		queryParams = append(queryParams, param)
	}
	_ = object
	_ = numberOrInt
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       GeneratorName + " API",
			"version":     GeneratorVersion,
			"description": "Run paired artificial-society experiments. Responses are schema v3 archives with full metadata, automatic clusters, plain-language analysis, and LLM guidance. Recommended LLM workflow: first call POST /api/simulate with recordFrames=false for a compact summary, then request recordFrames=true only when the timeline is needed.",
		},
		"servers": []map[string]any{{"url": "/"}},
		"paths": map[string]any{
			"/api/health": map[string]any{"get": map[string]any{"summary": "Health check", "responses": map[string]any{"200": map[string]any{"description": "Service is ready"}}}},
			"/api/meta":   map[string]any{"get": map[string]any{"summary": "Defaults, limits, world presets, cluster rules", "responses": map[string]any{"200": map[string]any{"description": "Metadata"}}}},
			"/api/simulate": map[string]any{
				"post": map[string]any{
					"summary": "Run a paired experiment or batch and return a schema v3 archive",
					"requestBody": map[string]any{
						"required": false,
						"content":  map[string]any{"application/json": map[string]any{"schema": simRequestSchema}},
					},
					"responses": map[string]any{
						"200": map[string]any{"description": "Schema v3 archive (see result.summary, llmGuide, dataDictionary)"},
						"400": map[string]any{"description": "Validation error with error.field and error.message"},
					},
				},
				"get": map[string]any{
					"summary":    "Run with query parameters",
					"parameters": queryParams,
					"responses":  map[string]any{"200": map[string]any{"description": "Schema v3 archive"}, "400": map[string]any{"description": "Validation error"}},
				},
			},
		},
	}
}

func handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, openAPIDocument())
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": map[string]any{"code": "method_not_allowed", "message": "use GET"}})
		return
	}
	if r.URL.Path != "/" && r.URL.Path != "/individual-vs-collective.html" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(indexHTML)
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": map[string]any{"code": "not_found", "message": "unknown API endpoint; see GET /api/meta"}})
		return
	}
	http.NotFound(w, r)
}
