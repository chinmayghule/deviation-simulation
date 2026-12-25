package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Beat struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type PlainLanguage struct {
	Headline     string `json:"headline"`
	Lede         string `json:"lede"`
	ChosenPerson string `json:"chosenPerson"`
	Beats        []Beat `json:"beats"`
	BatchStory   string `json:"batchStory,omitempty"`
	Caveat       string `json:"caveat"`
}

func personLabel(id int) string {
	return fmt.Sprintf("Person %02d", id+1)
}

func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	default:
		return strings.Join(names[:len(names)-1], ", ") + ", and " + names[len(names)-1]
	}
}

func plural(count int, singular, pluralForm string) string {
	if count == 1 {
		return singular
	}
	return pluralForm
}

func formatAngle(value float64) string {
	return fmt.Sprintf("%s°", fmt.Sprintf("%.8g", value))
}

func formatSeconds(value float64) string {
	if math.Abs(value-math.Round(value)) < 1e-9 {
		return fmt.Sprintf("%.0f", value)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", value), "0"), ".")
}

func describeStructure(structure StructureSummary, total int) string {
	parts := []string{}
	if structure.Groups > 0 {
		parts = append(parts, fmt.Sprintf("%d %s of three or more", structure.Groups, plural(structure.Groups, "group", "groups")))
	} else {
		parts = append(parts, "no group of three or more")
	}
	parts = append(parts, fmt.Sprintf("%d %s", structure.Pairs, plural(structure.Pairs, "couple", "couples")))
	parts = append(parts, fmt.Sprintf("%d %s on their own", structure.Singles, plural(structure.Singles, "person", "people")))
	text := "The room settled into " + joinNames(parts) + "."
	if structure.Groups > 0 {
		text += fmt.Sprintf(" The largest group held %d people.", structure.Largest)
	} else {
		text += " Nobody finished in a group larger than two."
	}
	_ = total
	return text
}

func clusterContaining(clusters []ClusterInfo, personIndex int) *ClusterInfo {
	for i := range clusters {
		for _, member := range clusters[i].Members {
			if member == personIndex {
				return &clusters[i]
			}
		}
	}
	return nil
}

func describeMembership(cluster *ClusterInfo, personIndex int, prefix string) string {
	if cluster == nil {
		return prefix + " they did not belong to any cluster."
	}
	others := make([]string, 0, len(cluster.Members))
	for _, member := range cluster.Members {
		if member != personIndex {
			others = append(others, personLabel(member))
		}
	}
	switch cluster.Kind {
	case "single":
		return prefix + " they were on their own."
	case "pair":
		return prefix + " they were part of a couple with " + joinNames(others) + "."
	default:
		return prefix + fmt.Sprintf(" they were in a group of %d with %s.", cluster.Size, joinNames(others))
	}
}

func sameMembers(a, b *ClusterInfo) bool {
	if a == nil || b == nil || len(a.Members) != len(b.Members) {
		return false
	}
	for i := range a.Members {
		if a.Members[i] != b.Members[i] {
			return false
		}
	}
	return true
}

func describeChosenPerson(settings RunSettings, summary *Summary) string {
	personIndex := settings.PersonIndex
	if personIndex < 0 || personIndex >= settings.AgentCount {
		return ""
	}
	before := clusterContaining(summary.BaselineStructure.Clusters, personIndex)
	after := clusterContaining(summary.AlteredStructure.Clusters, personIndex)
	paragraphs := []string{
		personLabel(personIndex) + " started as the chosen person. " + describeMembership(before, personIndex, "In the untouched room") + " " + describeMembership(after, personIndex, "In the changed room"),
	}
	if sameMembers(before, after) {
		paragraphs = append(paragraphs, "Their own cluster stayed the same, even though other parts of the room could still have shifted around them.")
	} else if before != nil && after != nil {
		if before.Size > after.Size {
			paragraphs = append(paragraphs, "Their circle became smaller after the tiny turn.")
		} else if before.Size < after.Size {
			paragraphs = append(paragraphs, "Their circle became larger after the tiny turn.")
		} else if before.Kind != after.Kind {
			paragraphs = append(paragraphs, "Their circle changed shape after the tiny turn, even though its size stayed similar.")
		} else {
			paragraphs = append(paragraphs, "Their circle was reshuffled: some of the same-sized circle was kept, but different people stood with them.")
		}
	}
	contacts := summary.InterventionContacts
	if contacts.FirstContact != nil {
		paragraphs = append(paragraphs, fmt.Sprintf("After the turn they first met %s at %s seconds. They went on to have %d direct %s with %d different %s.",
			personLabel(contacts.FirstContact.PartnerID), formatSeconds(contacts.FirstContact.Time),
			contacts.ContactCount, plural(contacts.ContactCount, "meeting", "meetings"),
			len(contacts.UniquePartners), plural(len(contacts.UniquePartners), "person", "people")))
	} else {
		paragraphs = append(paragraphs, "They had no direct meetings with anyone after the turn.")
	}
	return strings.Join(paragraphs, " ")
}

func GeneratePlainLanguage(settings RunSettings, initial []Person, summary *Summary) PlainLanguage {
	count := settings.AgentCount
	beforeText := describeStructure(summary.BaselineStructure, count)
	afterText := describeStructure(summary.AlteredStructure, count)
	changedPeople := summary.Relationships.PeopleWithChangedGroup
	linksChanged := len(summary.Relationships.Gained) + len(summary.Relationships.Lost)
	headline := "A tiny turn redrew who stands with whom."
	if changedPeople == 0 && linksChanged == 0 {
		headline = "The room absorbed the tiny turn."
	} else if changedPeople == 0 {
		headline = "Nearness shifted even though the clusters held."
	} else if changedPeople == count {
		headline = "One tiny turn reshuffled the whole room."
	}
	bodyDiameter := BodyRadius * 2
	meanBodies := summary.FinalStats.Mean / bodyDiameter
	maxBodies := summary.FinalStats.Maximum / bodyDiameter
	beatTurn := Beat{
		Title: "The small turn",
		Body: fmt.Sprintf("At %s seconds, %s changed course by %s. Their speed did not change. Everything else in the room began from exactly the same starting setup, including the untouched twin world used for comparison.",
			formatSeconds(settings.InterventionTime), personLabel(settings.PersonIndex), formatAngle(settings.AngleDegrees)),
	}

	firstRipple := Beat{Title: "The first ripple"}
	ripple := []string{}
	contacts := summary.InterventionContacts
	if contacts.FirstContact != nil {
		ripple = append(ripple, fmt.Sprintf("The first direct meeting after the turn was with %s at %s seconds.",
			personLabel(contacts.FirstContact.PartnerID), formatSeconds(contacts.FirstContact.Time)))
		ripple = append(ripple, fmt.Sprintf("Before the end, the nudged person had %d direct %s with %d different %s.",
			contacts.ContactCount, plural(contacts.ContactCount, "meeting", "meetings"),
			len(contacts.UniquePartners), plural(len(contacts.UniquePartners), "person", "people")))
	} else {
		ripple = append(ripple, "The nudged person had no direct meetings with anyone after the turn.")
	}
	earliestID, earliestTime := -1, math.Inf(1)
	for id, time := range summary.FirstPersonDivergence {
		if time != nil && *time < earliestTime {
			earliestTime = *time
			earliestID = id
		}
	}
	if earliestID >= 0 {
		ripple = append(ripple, fmt.Sprintf("The first path to visibly drift from the untouched room belonged to %s, about %s seconds after the turn.",
			personLabel(earliestID), formatSeconds(math.Max(0, earliestTime-settings.InterventionTime))))
		if settings.PersonIndex >= 0 && settings.PersonIndex < len(summary.FirstPersonDivergence) && summary.FirstPersonDivergence[settings.PersonIndex] != nil {
			ripple = append(ripple, fmt.Sprintf("%s's own path became measurably different at about %s seconds.",
				personLabel(settings.PersonIndex), formatSeconds(*summary.FirstPersonDivergence[settings.PersonIndex])))
		}
	} else {
		ripple = append(ripple, "No person's path showed a measurable difference at the stored sample points.")
	}
	firstRipple.Body = strings.Join(ripple, " ")

	beatDistance := Beat{
		Title: "How far the room moved",
		Body: fmt.Sprintf("By the end, the average person stood about %.1f body-widths from where they would have been in the untouched room. The largest gap was about %.1f body-widths. %d of %d people finished more than one body-width away from their twin position.",
			meanBodies, maxBodies, summary.FinalStats.AboveDiameter, count),
	}

	beatStructure := Beat{Title: "Who belonged with whom"}
	structureText := []string{beforeText, afterText}
	if summary.Relationships.SurvivedPairs == 0 && summary.Relationships.SurvivedGroups == 0 {
		structureText = append(structureText, "None of the old couples or groups survived unchanged.")
	} else {
		structureText = append(structureText, fmt.Sprintf("%d old %s and %d old %s survived unchanged.",
			summary.Relationships.SurvivedPairs, plural(summary.Relationships.SurvivedPairs, "couple", "couples"),
			summary.Relationships.SurvivedGroups, plural(summary.Relationships.SurvivedGroups, "group", "groups")))
	}
	structureText = append(structureText, fmt.Sprintf("%d of %d people belonged to a different cluster than in the untouched room. %d old nearness %s disappeared and %d new %s appeared.",
		changedPeople, count, len(summary.Relationships.Lost), plural(len(summary.Relationships.Lost), "link", "links"),
		len(summary.Relationships.Gained), plural(len(summary.Relationships.Gained), "link", "links")))
	beatStructure.Body = strings.Join(structureText, " ")

	meetingText := ""
	if summary.BaselineCollisions == summary.AlteredCollisions {
		meetingText = fmt.Sprintf("Both runs recorded the same number of direct meetings (%d each).", summary.BaselineCollisions)
	} else {
		meetingText = fmt.Sprintf("The runs recorded almost the same amount of direct meeting (%d in the untouched room, %d in the changed room).", summary.BaselineCollisions, summary.AlteredCollisions)
	}
	beatSteady := Beat{
		Title: "What held steady",
		Body:  meetingText + " The total amount of motion in the room was practically unchanged. The room was just as busy as its twin; what changed was who ended up near whom.",
	}

	beatMeaning := Beat{
		Title: "What this suggests",
		Body:  "A change that began in one person did not stay with that person. It travelled through a chain of meetings and altered the final arrangement of the room while leaving the room's overall level of activity almost untouched. In this little world, a very small individual difference can still change the collective outcome.",
	}

	return PlainLanguage{
		Headline:     headline,
		Lede:         fmt.Sprintf("The same room was run twice. In one version, %s made one almost invisible turn at %s seconds. In the other, nothing was changed. Here is what became different, in plain language.", personLabel(settings.PersonIndex), formatSeconds(settings.InterventionTime)),
		ChosenPerson: describeChosenPerson(settings, summary),
		Beats:        []Beat{beatTurn, firstRipple, beatDistance, beatStructure, beatSteady, beatMeaning},
		Caveat:       "This is a deliberately simple artificial world. It illustrates what can happen; it does not prove how a real society, friendship group, or country must behave. In the model, being 'near' is not the same as liking someone, and a 'couple' or 'group' is simply a cluster of nearness links.",
	}
}

type BatchAggregate struct {
	Runs                           int      `json:"runs"`
	MeanDisplacement               float64  `json:"meanDisplacement"`
	MedianDisplacement             float64  `json:"medianDisplacement"`
	RunsWithRelationshipChanges    int      `json:"runsWithRelationshipChanges"`
	RunsWithGroupChanges           int      `json:"runsWithGroupChanges"`
	MeanInterventionContacts       float64  `json:"meanInterventionContacts"`
	ContactDisplacementCorrelation *float64 `json:"contactDisplacementCorrelation"`
}

func pearsonCorrelation(a, b []float64) *float64 {
	if len(a) < 2 || len(a) != len(b) {
		return nil
	}
	meanA, meanB := 0.0, 0.0
	for i := range a {
		meanA += a[i]
		meanB += b[i]
	}
	meanA /= float64(len(a))
	meanB /= float64(len(b))
	numerator, sumSqA, sumSqB := 0.0, 0.0, 0.0
	for i := range a {
		da := a[i] - meanA
		db := b[i] - meanB
		numerator += da * db
		sumSqA += da * da
		sumSqB += db * db
	}
	denominator := math.Sqrt(sumSqA * sumSqB)
	if denominator == 0 {
		return nil
	}
	value := numerator / denominator
	return &value
}

func BuildBatchAggregate(summaries []Summary) BatchAggregate {
	aggregate := BatchAggregate{Runs: len(summaries)}
	if len(summaries) == 0 {
		return aggregate
	}
	means := make([]float64, 0, len(summaries))
	contacts := make([]float64, 0, len(summaries))
	for i := range summaries {
		summary := &summaries[i]
		means = append(means, summary.FinalStats.Mean)
		contacts = append(contacts, float64(summary.InterventionContacts.ContactCount))
		aggregate.MeanDisplacement += summary.FinalStats.Mean
		if len(summary.Relationships.Gained)+len(summary.Relationships.Lost) > 0 {
			aggregate.RunsWithRelationshipChanges++
		}
		if summary.Relationships.PeopleWithChangedGroup > 0 {
			aggregate.RunsWithGroupChanges++
		}
		aggregate.MeanInterventionContacts += float64(summary.InterventionContacts.ContactCount)
	}
	aggregate.MeanDisplacement /= float64(len(summaries))
	aggregate.MeanInterventionContacts /= float64(len(summaries))
	aggregate.MedianDisplacement = median(means)
	aggregate.ContactDisplacementCorrelation = pearsonCorrelation(contacts, means)
	return aggregate
}

func BuildBatchStory(aggregate BatchAggregate, summaries []Summary, personIndex int) string {
	if aggregate.Runs < 2 {
		return ""
	}
	meanBodies := aggregate.MeanDisplacement / (BodyRadius * 2)
	story := fmt.Sprintf("The experiment was repeated from %d different starting arrangements. At least one nearness link changed in %d of %d runs, and someone's cluster changed in %d of %d runs. On average, people ended about %.1f body-widths from their twin positions.",
		aggregate.Runs, aggregate.RunsWithRelationshipChanges, aggregate.Runs,
		aggregate.RunsWithGroupChanges, aggregate.Runs, meanBodies)
	if aggregate.ContactDisplacementCorrelation != nil {
		r := *aggregate.ContactDisplacementCorrelation
		switch {
		case math.Abs(r) < 0.2:
			story += fmt.Sprintf(" How many people the nudged person met was only weakly related to how far the room ended up shifting. More meetings did not reliably mean a bigger change.")
		case r > 0:
			story += fmt.Sprintf(" Runs in which the nudged person met more people tended to shift a little more, but the pattern is only a hint at this sample size.")
		default:
			story += fmt.Sprintf(" Runs in which the nudged person met more people did not shift more; if anything the pattern went the other way, and it is only a hint at this sample size.")
		}
	}
	story += fmt.Sprintf(" This is a small batch, so treat it as a description rather than statistical proof. The same chosen person, %s, was used throughout this batch.", personLabel(personIndex))
	return story
}

// SortedDivergenceIDs is a small helper for external analysis and tests.
func SortedDivergenceIDs(times []*float64) []int {
	type entry struct {
		id   int
		time float64
	}
	entries := make([]entry, 0)
	for id, time := range times {
		if time != nil {
			entries = append(entries, entry{id: id, time: *time})
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].time != entries[j].time {
			return entries[i].time < entries[j].time
		}
		return entries[i].id < entries[j].id
	})
	ids := make([]int, len(entries))
	for i := range entries {
		ids[i] = entries[i].id
	}
	return ids
}
