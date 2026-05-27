package whatlanggo

type trigram struct {
	trigram string
	count   int
}

// convert punctuations and digits to space.
func toTrigramChar(ch rune) rune { _ = "STUB: not implemented"; return 0 }

func getTrigramsWithPositions(text string) map[string]int { _ = "STUB: not implemented"; return nil }

func count(text string) map[string]int { _ = "STUB: not implemented"; return nil }
