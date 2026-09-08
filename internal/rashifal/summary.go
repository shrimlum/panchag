package rashifal

import "strings"

// BuildSummary returns short EN/NE copy from sector lists.
func BuildSummary(sec Sectors) (en, ne string) {
	if len(sec.Positive) == 0 && len(sec.Cautious) == 0 {
		return "", ""
	}
	var enParts, neParts []string
	if len(sec.Positive) > 0 {
		enParts = append(enParts, "Favorable for "+joinLabelsEN(sec.Positive)+".")
		neParts = append(neParts, joinLabelsNE(sec.Positive)+" का लागि अनुकूल।")
	}
	if len(sec.Cautious) > 0 {
		enParts = append(enParts, "Stay cautious around "+joinLabelsEN(sec.Cautious)+".")
		neParts = append(neParts, joinLabelsNE(sec.Cautious)+" मा सावधान रहनुहोस्।")
	}
	return strings.Join(enParts, " "), strings.Join(neParts, " ")
}

func joinLabelsEN(hits []SectorHit) string {
	labels := make([]string, len(hits))
	for i, h := range hits {
		labels[i] = h.LabelEN
	}
	return joinNatural(labels)
}

func joinLabelsNE(hits []SectorHit) string {
	labels := make([]string, len(hits))
	for i, h := range hits {
		labels[i] = h.LabelNE
	}
	return strings.Join(labels, ", ")
}

func joinNatural(parts []string) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	case 2:
		return parts[0] + " and " + parts[1]
	default:
		return strings.Join(parts[:len(parts)-1], ", ") + ", and " + parts[len(parts)-1]
	}
}
