package season

// SchemeTropicalSunCardinalsV1 identifies tropical equinox/solstice timings.
const SchemeTropicalSunCardinalsV1 = "tropical_sun_cardinals_v1"

// Kind is one of the four tropical Sun cardinal points.
type Kind string

const (
	KindVernalEquinox   Kind = "vernal_equinox"
	KindSummerSolstice  Kind = "summer_solstice"
	KindAutumnalEquinox Kind = "autumnal_equinox"
	KindWinterSolstice  Kind = "winter_solstice"
)

// AllKinds returns the four cardinal kinds in seasonal order.
func AllKinds() []Kind {
	return []Kind{
		KindVernalEquinox,
		KindSummerSolstice,
		KindAutumnalEquinox,
		KindWinterSolstice,
	}
}

// TargetLongitude returns the tropical ecliptic longitude for kind, or -1 if unknown.
func TargetLongitude(k Kind) float64 {
	switch k {
	case KindVernalEquinox:
		return 0
	case KindSummerSolstice:
		return 90
	case KindAutumnalEquinox:
		return 180
	case KindWinterSolstice:
		return 270
	default:
		return -1
	}
}

// Names returns English and Nepali display names for kind.
func Names(k Kind) (en, ne string) {
	switch k {
	case KindVernalEquinox:
		return "Vernal Equinox", "वसन्त विषुव"
	case KindSummerSolstice:
		return "Summer Solstice", "ग्रीष्म अयनान्त"
	case KindAutumnalEquinox:
		return "Autumnal Equinox", "शरद विषुव"
	case KindWinterSolstice:
		return "Winter Solstice", "शीत अयनान्त"
	default:
		return "", ""
	}
}
