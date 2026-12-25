package main

import (
	"math"
	"sort"
)

const (
	DefaultWorldWidth    = 720.0
	DefaultWorldHeight   = 440.0
	DefaultAgentCount    = 24
	DefaultDuration      = 60.0
	DefaultIntervention  = 12.0
	DefaultPersonIndex   = 0
	DefaultAngleDegrees  = 0.0001
	DefaultProximity     = 56.0
	DefaultSeed          = 20261225
	DefaultBatchCount    = 1
	BodyRadius           = 12.0
	TimeStep             = 1.0 / 240.0
	SampleEverySteps     = 12
	MinimumPlacementGap  = 2.0
	CollisionRestitution = 1.0
	MinAgents            = 6
	MaxAgentsHard        = 200
	MinWorldWidth        = 480.0
	MaxWorldWidth        = 2000.0
	MinWorldHeight       = 320.0
	MaxWorldHeight       = 1400.0
	MinDuration          = 10.0
	MaxDuration          = 180.0
	MinProximity         = 18.0
	MaxProximity         = 180.0
	MaxBatchCount        = 20
)

var SampleInterval = TimeStep * SampleEverySteps

var Palette = []string{
	"#3478b9", "#d17b31", "#2d8b68", "#8058ad", "#bd5260", "#6d8737",
	"#a47a21", "#328d99", "#6b6fbc", "#b15e91", "#5b819b", "#9a704a",
}

// Person is one participant in the tiny artificial society.
type Person struct {
	ID     int     `json:"id"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Vx     float64 `json:"vx"`
	Vy     float64 `json:"vy"`
	Radius float64 `json:"radius"`
	Color  string  `json:"color"`
}

// Frame stores the sampled geometry needed to inspect and analyse the run.
// Velocities are kept in memory for internal statistics but are not exported.
type Frame struct {
	Time       float64   `json:"time"`
	Positions  []float64 `json:"positions"`
	Velocities []float64 `json:"-"`
}

type DivergencePoint struct {
	Time          float64 `json:"time"`
	Mean          float64 `json:"mean"`
	Maximum       float64 `json:"maximum"`
	AboveDiameter int     `json:"aboveDiameter"`
}

type RunSettings struct {
	AgentCount       int     `json:"agentCount"`
	WorldWidth       float64 `json:"worldWidth"`
	WorldHeight      float64 `json:"worldHeight"`
	Duration         float64 `json:"duration"`
	InterventionTime float64 `json:"interventionTime"`
	PersonIndex      int     `json:"personIndex"`
	AngleDegrees     float64 `json:"angleDegrees"`
	ProximityRadius  float64 `json:"proximityRadius"`
	Seed             int64   `json:"seed"`
	BatchCount       int     `json:"batchCount"`
	RecordFrames     bool    `json:"recordFrames"`
}

func DefaultSettings() RunSettings {
	return RunSettings{
		AgentCount:       DefaultAgentCount,
		WorldWidth:       DefaultWorldWidth,
		WorldHeight:      DefaultWorldHeight,
		Duration:         DefaultDuration,
		InterventionTime: DefaultIntervention,
		PersonIndex:      DefaultPersonIndex,
		AngleDegrees:     DefaultAngleDegrees,
		ProximityRadius:  DefaultProximity,
		Seed:             DefaultSeed,
		BatchCount:       DefaultBatchCount,
		RecordFrames:     true,
	}
}

// MaxAgentsForWorld keeps the room from becoming impossibly crowded.
func MaxAgentsForWorld(width, height float64) int {
	capacity := int(math.Floor((width * height) / 6500.0))
	if capacity < MinAgents {
		capacity = MinAgents
	}
	if capacity > MaxAgentsHard {
		capacity = MaxAgentsHard
	}
	return capacity
}

// SeededRandom mirrors mulberry32 from the original page, bit for bit.
type SeededRandom struct{ state uint32 }

func NewSeededRandom(seed uint32) *SeededRandom {
	if seed == 0 {
		seed = 1
	}
	return &SeededRandom{state: seed}
}

func (r *SeededRandom) Next() float64 {
	r.state += 0x6D2B79F5
	value := r.state
	value = (value ^ (value >> 15)) * (value | 1)
	value ^= value + (value^(value>>7))*(value|61)
	return float64(value^(value>>14)) / 4294967296.0
}

// jsHypot mirrors the scaling form of Math.hypot used by V8. Matching it keeps
// the Go port aligned with the original browser engine to floating-point detail.
func jsHypot(x, y float64) float64 {
	x = math.Abs(x)
	y = math.Abs(y)
	if math.IsInf(x, 1) || math.IsInf(y, 1) {
		return math.Inf(1)
	}
	if math.IsNaN(x) || math.IsNaN(y) {
		return math.NaN()
	}
	if x < y {
		x, y = y, x
	}
	if x == 0 {
		return 0
	}
	r := y / x
	return x * math.Sqrt(1+r*r)
}

func distance(x1, y1, x2, y2 float64) float64 {
	return jsHypot(x2-x1, y2-y1)
}

// CreateInitialPeople makes a non-overlapping set of starting positions and speeds.
func CreateInitialPeople(count int, width, height float64, seed uint32) []Person {
	random := NewSeededRandom(seed)
	people := make([]Person, 0, count)
	radius := BodyRadius
	minimumDistance := radius*2 + MinimumPlacementGap
	maxAttempts := count * 3000
	attempts := 0
	for len(people) < count && attempts < maxAttempts {
		attempts++
		angle := random.Next() * math.Pi * 2
		speed := 52 + random.Next()*60
		candidate := Person{
			ID:     len(people),
			X:      radius + random.Next()*(width-radius*2),
			Y:      radius + random.Next()*(height-radius*2),
			Vx:     math.Cos(angle) * speed,
			Vy:     math.Sin(angle) * speed,
			Radius: radius,
			Color:  Palette[len(people)%len(Palette)],
		}
		clear := true
		for _, other := range people {
			if distance(candidate.X, candidate.Y, other.X, other.Y) < minimumDistance {
				clear = false
				break
			}
		}
		if clear {
			people = append(people, candidate)
		}
	}
	if len(people) < count {
		columns := int(math.Ceil(math.Sqrt(float64(count) * width / height)))
		rows := int(math.Ceil(float64(count) / float64(columns)))
		for len(people) < count {
			id := len(people)
			angle := random.Next() * math.Pi * 2
			speed := 52 + random.Next()*60
			column := id % columns
			row := id / columns
			people = append(people, Person{
				ID:     id,
				X:      radius + (float64(column)+0.5)*(width-radius*2)/float64(columns),
				Y:      radius + (float64(row)+0.5)*(height-radius*2)/float64(rows),
				Vx:     math.Cos(angle) * speed,
				Vy:     math.Sin(angle) * speed,
				Radius: radius,
				Color:  Palette[id%len(Palette)],
			})
		}
	}
	return people
}

type collisionEvent struct {
	time          float64
	first, second int
}

type Simulation struct {
	people                 []Person
	width, height          float64
	collisionCount         int
	wallCollisionCount     int
	time                   float64
	collisionEvents        []collisionEvent
	individualCollisionCnt []int
	partners               []map[int]struct{}
}

func NewSimulation(initial []Person, width, height float64) *Simulation {
	people := make([]Person, len(initial))
	copy(people, initial)
	partners := make([]map[int]struct{}, len(people))
	for i := range partners {
		partners[i] = map[int]struct{}{}
	}
	return &Simulation{
		people:                 people,
		width:                  width,
		height:                 height,
		individualCollisionCnt: make([]int, len(people)),
		partners:               partners,
	}
}

// RotateDirection changes one person's course without changing their speed.
func (s *Simulation) RotateDirection(personIndex int, angleDegrees float64) error {
	if personIndex < 0 || personIndex >= len(s.people) {
		return &ValidationError{Field: "personIndex", Message: "Person index does not exist."}
	}
	person := &s.people[personIndex]
	angle := angleDegrees * math.Pi / 180
	cosine := math.Cos(angle)
	sine := math.Sin(angle)
	oldVx := person.Vx
	oldVy := person.Vy
	person.Vx = oldVx*cosine - oldVy*sine
	person.Vy = oldVx*sine + oldVy*cosine
	return nil
}

func (s *Simulation) Step(dt float64) {
	s.time += dt
	for i := range s.people {
		s.people[i].X += s.people[i].Vx * dt
		s.people[i].Y += s.people[i].Vy * dt
	}
	for i := range s.people {
		s.resolveWall(&s.people[i])
	}
	for first := 0; first < len(s.people); first++ {
		for second := first + 1; second < len(s.people); second++ {
			s.resolvePair(first, second)
		}
	}
	for i := range s.people {
		s.resolveWall(&s.people[i])
	}
}

func (s *Simulation) resolveWall(person *Person) {
	r := person.Radius
	if person.X < r {
		person.X = r
		person.Vx = math.Abs(person.Vx)
		s.wallCollisionCount++
	} else if person.X > s.width-r {
		person.X = s.width - r
		person.Vx = -math.Abs(person.Vx)
		s.wallCollisionCount++
	}
	if person.Y < r {
		person.Y = r
		person.Vy = math.Abs(person.Vy)
		s.wallCollisionCount++
	} else if person.Y > s.height-r {
		person.Y = s.height - r
		person.Vy = -math.Abs(person.Vy)
		s.wallCollisionCount++
	}
}

func (s *Simulation) resolvePair(firstIndex, secondIndex int) {
	first := &s.people[firstIndex]
	second := &s.people[secondIndex]
	dx := second.X - first.X
	dy := second.Y - first.Y
	separation := jsHypot(dx, dy)
	minimumDistance := first.Radius + second.Radius
	if separation >= minimumDistance {
		return
	}
	if separation < 1e-9 {
		dx = 1
		dy = 0
		separation = 1
	}
	normalX := dx / separation
	normalY := dy / separation
	overlap := minimumDistance - separation
	first.X -= normalX * overlap * 0.5
	first.Y -= normalY * overlap * 0.5
	second.X += normalX * overlap * 0.5
	second.Y += normalY * overlap * 0.5
	relativeNormalSpeed := (second.Vx-first.Vx)*normalX + (second.Vy-first.Vy)*normalY
	if relativeNormalSpeed < 0 {
		impulse := -(1 + CollisionRestitution) * relativeNormalSpeed / 2
		first.Vx -= impulse * normalX
		first.Vy -= impulse * normalY
		second.Vx += impulse * normalX
		second.Vy += impulse * normalY
		s.collisionCount++
		s.individualCollisionCnt[firstIndex]++
		s.individualCollisionCnt[secondIndex]++
		s.partners[firstIndex][secondIndex] = struct{}{}
		s.partners[secondIndex][firstIndex] = struct{}{}
		s.collisionEvents = append(s.collisionEvents, collisionEvent{time: s.time, first: firstIndex, second: secondIndex})
	}
}

func (s *Simulation) KineticEnergy() float64 {
	total := 0.0
	for _, person := range s.people {
		total += 0.5 * (person.Vx*person.Vx + person.Vy*person.Vy)
	}
	return total
}

func (s *Simulation) PartnerLists() [][]int {
	lists := make([][]int, len(s.people))
	for i, set := range s.partners {
		list := make([]int, 0, len(set))
		for id := range set {
			list = append(list, id)
		}
		sort.Ints(list)
		lists[i] = list
	}
	return lists
}

func (s *Simulation) Snapshot(time float64) Frame {
	n := len(s.people)
	positions := make([]float64, 0, n*2)
	velocities := make([]float64, 0, n*2)
	for _, person := range s.people {
		positions = append(positions, person.X, person.Y)
		velocities = append(velocities, person.Vx, person.Vy)
	}
	return Frame{
		Time:       time,
		Positions:  positions,
		Velocities: velocities,
	}
}

type ClusterInfo struct {
	ID       int    `json:"id"`
	Size     int    `json:"size"`
	Kind     string `json:"kind"`
	Members  []int  `json:"members"`
	Centroid Point  `json:"centroid"`
	Bounds   Bounds `json:"bounds"`
}

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Bounds struct {
	MinX float64 `json:"minX"`
	MinY float64 `json:"minY"`
	MaxX float64 `json:"maxX"`
	MaxY float64 `json:"maxY"`
}

type StructureSummary struct {
	Singles    int           `json:"singles"`
	Pairs      int           `json:"pairs"`
	Groups     int           `json:"groups"`
	Largest    int           `json:"largest"`
	Components [][]int       `json:"components"`
	Clusters   []ClusterInfo `json:"clusters"`
}

type Structure struct {
	Edges      map[string]bool
	Adjacency  [][]int
	Components [][]int
	Membership []string
	Summary    StructureSummary
}

func pairKey(a, b int) string {
	if a < b {
		return pairKeyString(a, b)
	}
	return pairKeyString(b, a)
}

func pairKeyString(a, b int) string {
	// Compact, unambiguous key.
	return string(rune('0'+a/100)) + string(rune('0'+(a/10)%10)) + string(rune('0'+a%10)) + ":" +
		string(rune('0'+b/100)) + string(rune('0'+(b/10)%10)) + string(rune('0'+b%10))
}

func parsePairKey(key string) [2]int {
	var a, b int
	for i := 0; i < 3; i++ {
		a = a*10 + int(key[i]-'0')
		b = b*10 + int(key[4+i]-'0')
	}
	return [2]int{a, b}
}

func position(frame Frame, personIndex int) (float64, float64) {
	return frame.Positions[personIndex*2], frame.Positions[personIndex*2+1]
}

// BuildStructure finds proximity links and connected clusters at one moment.
func BuildStructure(frame Frame, peopleCount int, proximityRadius float64) *Structure {
	edges := map[string]bool{}
	adjacency := make([][]int, peopleCount)
	thresholdSquared := proximityRadius * proximityRadius
	for first := 0; first < peopleCount; first++ {
		ax, ay := position(frame, first)
		for second := first + 1; second < peopleCount; second++ {
			bx, by := position(frame, second)
			dx := bx - ax
			dy := by - ay
			if dx*dx+dy*dy <= thresholdSquared {
				edges[pairKey(first, second)] = true
				adjacency[first] = append(adjacency[first], second)
				adjacency[second] = append(adjacency[second], first)
			}
		}
	}
	visited := make([]bool, peopleCount)
	components := make([][]int, 0)
	for start := 0; start < peopleCount; start++ {
		if visited[start] {
			continue
		}
		stack := []int{start}
		component := make([]int, 0)
		visited[start] = true
		for len(stack) > 0 {
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			component = append(component, current)
			for _, neighbour := range adjacency[current] {
				if !visited[neighbour] {
					visited[neighbour] = true
					stack = append(stack, neighbour)
				}
			}
		}
		sort.Ints(component)
		components = append(components, component)
	}
	sort.Slice(components, func(i, j int) bool {
		if len(components[i]) != len(components[j]) {
			return len(components[i]) > len(components[j])
		}
		return components[i][0] < components[j][0]
	})
	membership := make([]string, peopleCount)
	for _, component := range components {
		signature := ""
		for i, id := range component {
			if i > 0 {
				signature += ","
			}
			signature += itoa(id)
		}
		for _, id := range component {
			membership[id] = signature
		}
	}
	singles, pairs, groups, largest := 0, 0, 0, 0
	clusters := make([]ClusterInfo, 0, len(components))
	for clusterIndex, component := range components {
		switch {
		case len(component) == 1:
			singles++
		case len(component) == 2:
			pairs++
		default:
			groups++
		}
		if len(component) > largest {
			largest = len(component)
		}
		kind := "group"
		if len(component) == 1 {
			kind = "single"
		} else if len(component) == 2 {
			kind = "pair"
		}
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		sumX, sumY := 0.0, 0.0
		for _, id := range component {
			x, y := position(frame, id)
			sumX += x
			sumY += y
			minX = math.Min(minX, x)
			minY = math.Min(minY, y)
			maxX = math.Max(maxX, x)
			maxY = math.Max(maxY, y)
		}
		clusters = append(clusters, ClusterInfo{
			ID:       clusterIndex,
			Size:     len(component),
			Kind:     kind,
			Members:  append([]int{}, component...),
			Centroid: Point{X: sumX / float64(len(component)), Y: sumY / float64(len(component))},
			Bounds:   Bounds{MinX: minX, MinY: minY, MaxX: maxX, MaxY: maxY},
		})
	}
	summary := StructureSummary{
		Singles: singles, Pairs: pairs, Groups: groups, Largest: largest,
		Components: components, Clusters: clusters,
	}
	return &Structure{Edges: edges, Adjacency: adjacency, Components: components, Membership: membership, Summary: summary}
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := make([]byte, 0, 12)
	for value > 0 {
		digits = append(digits, byte('0'+value%10))
		value /= 10
	}
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	return string(digits)
}

type TrajectoryStats struct {
	Mean                   float64   `json:"mean"`
	RMS                    float64   `json:"rms"`
	Maximum                float64   `json:"maximum"`
	Median                 float64   `json:"median"`
	AboveOnePixel          int       `json:"aboveOnePixel"`
	AboveDiameter          int       `json:"aboveDiameter"`
	MeanVelocityDifference float64   `json:"meanVelocityDifference"`
	Displacements          []float64 `json:"displacements"`
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64{}, values...)
	sort.Float64s(sorted)
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}

func CompareTrajectories(baseFrame, altFrame Frame, peopleCount int, radius float64) TrajectoryStats {
	displacements := make([]float64, peopleCount)
	total, squaredTotal, maximum, totalVelocityDifference := 0.0, 0.0, 0.0, 0.0
	aboveOnePixel, aboveDiameter := 0, 0
	for id := 0; id < peopleCount; id++ {
		offset := id * 2
		dx := altFrame.Positions[offset] - baseFrame.Positions[offset]
		dy := altFrame.Positions[offset+1] - baseFrame.Positions[offset+1]
		displacement := jsHypot(dx, dy)
		vdx := altFrame.Velocities[offset] - baseFrame.Velocities[offset]
		vdy := altFrame.Velocities[offset+1] - baseFrame.Velocities[offset+1]
		velocityDifference := jsHypot(vdx, vdy)
		displacements[id] = displacement
		total += displacement
		squaredTotal += displacement * displacement
		maximum = math.Max(maximum, displacement)
		totalVelocityDifference += velocityDifference
		if displacement >= 1 {
			aboveOnePixel++
		}
		if displacement >= radius*2 {
			aboveDiameter++
		}
	}
	return TrajectoryStats{
		Mean:                   total / float64(peopleCount),
		RMS:                    math.Sqrt(squaredTotal / float64(peopleCount)),
		Maximum:                maximum,
		Median:                 median(displacements),
		AboveOnePixel:          aboveOnePixel,
		AboveDiameter:          aboveDiameter,
		MeanVelocityDifference: totalVelocityDifference / float64(peopleCount),
		Displacements:          displacements,
	}
}

type Relationships struct {
	Gained                 [][2]int `json:"gained"`
	Lost                   [][2]int `json:"lost"`
	PeopleWithChangedGroup int      `json:"peopleWithChangedGroup"`
	SurvivedPairs          int      `json:"survivedPairs"`
	SurvivedGroups         int      `json:"survivedGroups"`
}

type StructureComparison struct {
	Baseline                  *Structure
	Altered                   *Structure
	Gained                    [][2]int
	Lost                      [][2]int
	PeopleWithChangedGroup    int
	InteractionPartnerChanges int
	SurvivedPairs             int
	SurvivedGroups            int
}

func componentSignature(component []int) string {
	signature := ""
	for i, id := range component {
		if i > 0 {
			signature += ","
		}
		signature += itoa(id)
	}
	return signature
}

func CompareStructures(baseFrame, altFrame Frame, peopleCount int, proximityRadius float64, basePartners, altPartners [][]int) *StructureComparison {
	baseline := BuildStructure(baseFrame, peopleCount, proximityRadius)
	altered := BuildStructure(altFrame, peopleCount, proximityRadius)
	gained := make([][2]int, 0)
	lost := make([][2]int, 0)
	for key := range altered.Edges {
		if !baseline.Edges[key] {
			gained = append(gained, parsePairKey(key))
		}
	}
	for key := range baseline.Edges {
		if !altered.Edges[key] {
			lost = append(lost, parsePairKey(key))
		}
	}
	sort.Slice(gained, func(i, j int) bool {
		if gained[i][0] != gained[j][0] {
			return gained[i][0] < gained[j][0]
		}
		return gained[i][1] < gained[j][1]
	})
	sort.Slice(lost, func(i, j int) bool {
		if lost[i][0] != lost[j][0] {
			return lost[i][0] < lost[j][0]
		}
		return lost[i][1] < lost[j][1]
	})
	changedGroups := 0
	for id := 0; id < peopleCount; id++ {
		if baseline.Membership[id] != altered.Membership[id] {
			changedGroups++
		}
	}
	partnerChanges := 0
	if basePartners != nil && altPartners != nil {
		for id := 0; id < peopleCount; id++ {
			baseSet := map[int]bool{}
			for _, v := range basePartners[id] {
				baseSet[v] = true
			}
			altSet := map[int]bool{}
			for _, v := range altPartners[id] {
				altSet[v] = true
			}
			if len(baseSet) != len(altSet) {
				partnerChanges++
				continue
			}
			for v := range baseSet {
				if !altSet[v] {
					partnerChanges++
					break
				}
			}
		}
	}
	alteredComponents := map[string]bool{}
	for _, component := range altered.Components {
		alteredComponents[componentSignature(component)] = true
	}
	survivedPairs, survivedGroups := 0, 0
	for _, component := range baseline.Components {
		if len(component) >= 2 && alteredComponents[componentSignature(component)] {
			if len(component) == 2 {
				survivedPairs++
			} else {
				survivedGroups++
			}
		}
	}
	return &StructureComparison{
		Baseline: baseline, Altered: altered,
		Gained: gained, Lost: lost,
		PeopleWithChangedGroup:    changedGroups,
		InteractionPartnerChanges: partnerChanges,
		SurvivedPairs:             survivedPairs, SurvivedGroups: survivedGroups,
	}
}

type PeakMean struct {
	Value float64 `json:"value"`
	Time  float64 `json:"time"`
}

type ContactInfo struct {
	Time      float64 `json:"time"`
	PartnerID int     `json:"partnerId"`
}

type InterventionContacts struct {
	ContactCount   int          `json:"contactCount"`
	UniquePartners []int        `json:"uniquePartners"`
	FirstContact   *ContactInfo `json:"firstContact"`
}

type WorldInfo struct {
	Width           float64 `json:"width"`
	Height          float64 `json:"height"`
	Radius          float64 `json:"radius"`
	BodyDiameter    float64 `json:"bodyDiameter"`
	ProximityRadius float64 `json:"proximityRadius"`
	TimeStep        float64 `json:"timeStep"`
	SampleInterval  float64 `json:"sampleInterval"`
	CollisionRule   string  `json:"collisionRule"`
	BoundaryRule    string  `json:"boundaryRule"`
}

type Summary struct {
	FinalStats                TrajectoryStats      `json:"finalStats"`
	BaselineStructure         StructureSummary     `json:"baselineStructure"`
	AlteredStructure          StructureSummary     `json:"alteredStructure"`
	Relationships             Relationships        `json:"relationships"`
	InteractionPartnerChanges int                  `json:"interactionPartnerChanges"`
	BaselineCollisions        int                  `json:"baselineCollisions"`
	AlteredCollisions         int                  `json:"alteredCollisions"`
	BaselineWallBounces       int                  `json:"baselineWallBounces"`
	AlteredWallBounces        int                  `json:"alteredWallBounces"`
	BaselinePartners          [][]int              `json:"baselinePartners"`
	AlteredPartners           [][]int              `json:"alteredPartners"`
	BaselineEnergy            float64              `json:"baselineEnergy"`
	AlteredEnergy             float64              `json:"alteredEnergy"`
	EnergyDifferencePercent   float64              `json:"energyDifferencePercent"`
	PeakMean                  PeakMean             `json:"peakMean"`
	FirstDetectableTime       *float64             `json:"firstDetectableTime"`
	FirstPersonDivergence     []*float64           `json:"firstPersonDivergence"`
	Samples                   int                  `json:"samples"`
	InterventionContacts      InterventionContacts `json:"interventionContacts"`
	World                     WorldInfo            `json:"world"`
	PlainLanguage             PlainLanguage        `json:"plainLanguage"`
}

type Result struct {
	Seed                   int64             `json:"seed"`
	ActualInterventionTime float64           `json:"actualInterventionTime"`
	BaselineFrames         []Frame           `json:"baselineFrames,omitempty"`
	AlteredFrames          []Frame           `json:"alteredFrames,omitempty"`
	Divergence             []DivergencePoint `json:"divergence,omitempty"`
	Summary                Summary           `json:"summary"`
	RecordFrames           bool              `json:"recordFrames"`
}

func RunExperiment(settings RunSettings, initial []Person, recordFrames bool) (*Result, error) {
	baseline := NewSimulation(initial, settings.WorldWidth, settings.WorldHeight)
	altered := NewSimulation(initial, settings.WorldWidth, settings.WorldHeight)
	stepCount := int(math.Round(settings.Duration / TimeStep))
	interventionStep := int(math.Round(settings.InterventionTime / TimeStep))
	if interventionStep < 0 {
		interventionStep = 0
	}
	if interventionStep > stepCount-1 {
		interventionStep = stepCount - 1
	}
	actualInterventionTime := float64(interventionStep) * TimeStep
	var baselineFrames, alteredFrames []Frame
	var divergence []DivergencePoint
	if recordFrames {
		baselineFrames = []Frame{baseline.Snapshot(0)}
		alteredFrames = []Frame{altered.Snapshot(0)}
		divergence = []DivergencePoint{{Time: 0, Mean: 0, Maximum: 0, AboveDiameter: 0}}
	}
	firstBaseline := baseline.Snapshot(0)
	firstAltered := altered.Snapshot(0)
	previousBaselineFrame := firstBaseline
	previousAlteredFrame := firstAltered
	peakMean := PeakMean{}
	var firstDetectableTime *float64
	firstPersonDivergence := make([]*float64, len(initial))
	sampleCount := 0
	for step := 0; step < stepCount; step++ {
		if step == interventionStep {
			if err := altered.RotateDirection(settings.PersonIndex, settings.AngleDegrees); err != nil {
				return nil, err
			}
		}
		baseline.Step(TimeStep)
		altered.Step(TimeStep)
		if (step+1)%SampleEverySteps == 0 || step == stepCount-1 {
			sampleTime := float64(step+1) * TimeStep
			baseFrame := baseline.Snapshot(sampleTime)
			altFrame := altered.Snapshot(sampleTime)
			stats := CompareTrajectories(baseFrame, altFrame, len(initial), BodyRadius)
			if stats.Mean > peakMean.Value {
				peakMean = PeakMean{Value: stats.Mean, Time: sampleTime}
			}
			if firstDetectableTime == nil && stats.Mean > 0.01 {
				value := sampleTime
				firstDetectableTime = &value
			}
			for personID, value := range stats.Displacements {
				if firstPersonDivergence[personID] == nil && value > 0.01 {
					t := sampleTime
					firstPersonDivergence[personID] = &t
				}
			}
			if recordFrames {
				baselineFrames = append(baselineFrames, baseFrame)
				alteredFrames = append(alteredFrames, altFrame)
				divergence = append(divergence, DivergencePoint{Time: sampleTime, Mean: stats.Mean, Maximum: stats.Maximum, AboveDiameter: stats.AboveDiameter})
			}
			previousBaselineFrame = baseFrame
			previousAlteredFrame = altFrame
			sampleCount++
		}
	}
	comparison := CompareStructures(
		previousBaselineFrame, previousAlteredFrame, len(initial), settings.ProximityRadius,
		baseline.PartnerLists(), altered.PartnerLists(),
	)
	trajectory := CompareTrajectories(previousBaselineFrame, previousAlteredFrame, len(initial), BodyRadius)
	baselineEnergy := baseline.KineticEnergy()
	alteredEnergy := altered.KineticEnergy()
	energyPercent := math.Abs(alteredEnergy-baselineEnergy) / math.Max(1e-12, baselineEnergy) * 100
	intContacts := make([]collisionEvent, 0)
	for _, event := range altered.collisionEvents {
		if event.time >= actualInterventionTime && (event.first == settings.PersonIndex || event.second == settings.PersonIndex) {
			intContacts = append(intContacts, event)
		}
	}
	uniquePartnersSet := map[int]bool{}
	for _, event := range intContacts {
		if event.first == settings.PersonIndex {
			uniquePartnersSet[event.second] = true
		} else {
			uniquePartnersSet[event.first] = true
		}
	}
	uniquePartners := make([]int, 0, len(uniquePartnersSet))
	for partner := range uniquePartnersSet {
		uniquePartners = append(uniquePartners, partner)
	}
	sort.Ints(uniquePartners)
	var firstContact *ContactInfo
	if len(intContacts) > 0 {
		first := intContacts[0]
		partner := first.first
		if first.first == settings.PersonIndex {
			partner = first.second
		}
		firstContact = &ContactInfo{Time: first.time, PartnerID: partner}
	}
	summary := Summary{
		FinalStats:        trajectory,
		BaselineStructure: comparison.Baseline.Summary,
		AlteredStructure:  comparison.Altered.Summary,
		Relationships: Relationships{
			Gained: comparison.Gained, Lost: comparison.Lost,
			PeopleWithChangedGroup: comparison.PeopleWithChangedGroup,
			SurvivedPairs:          comparison.SurvivedPairs, SurvivedGroups: comparison.SurvivedGroups,
		},
		InteractionPartnerChanges: comparison.InteractionPartnerChanges,
		BaselineCollisions:        baseline.collisionCount,
		AlteredCollisions:         altered.collisionCount,
		BaselineWallBounces:       baseline.wallCollisionCount,
		AlteredWallBounces:        altered.wallCollisionCount,
		BaselinePartners:          baseline.PartnerLists(),
		AlteredPartners:           altered.PartnerLists(),
		BaselineEnergy:            baselineEnergy,
		AlteredEnergy:             alteredEnergy,
		EnergyDifferencePercent:   energyPercent,
		PeakMean:                  peakMean,
		FirstDetectableTime:       firstDetectableTime,
		FirstPersonDivergence:     firstPersonDivergence,
		Samples:                   sampleCount + 1,
		InterventionContacts: InterventionContacts{
			ContactCount: len(intContacts), UniquePartners: uniquePartners, FirstContact: firstContact,
		},
		World: WorldInfo{
			Width: settings.WorldWidth, Height: settings.WorldHeight,
			Radius: BodyRadius, BodyDiameter: BodyRadius * 2,
			ProximityRadius: settings.ProximityRadius,
			TimeStep:        TimeStep, SampleInterval: SampleInterval,
			CollisionRule: "ideal elastic collision between equal-mass circular bodies",
			BoundaryRule:  "elastic reflection at the rectangular world boundary",
		},
	}
	summary.PlainLanguage = GeneratePlainLanguage(settings, initial, &summary)
	result := &Result{
		Seed:                   settings.Seed,
		ActualInterventionTime: actualInterventionTime,
		BaselineFrames:         baselineFrames,
		AlteredFrames:          alteredFrames,
		Divergence:             divergence,
		Summary:                summary,
		RecordFrames:           recordFrames,
	}
	return result, nil
}
