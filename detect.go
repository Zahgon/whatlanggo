package whatlanggo

import (
	"unicode"
)

// Detect language and script of the given text.
func Detect(text string) Info { _ = "STUB: not implemented"; return *new(Info) }

// DetectLang detects only the language by a given text.
func DetectLang(text string) Lang {
	_ = "STUB: not implemented"
	return *

	// DetectLangWithOptions detects only the language of the given text with the provided options.
	new(Lang)
}

func DetectLangWithOptions(text string, options Options) Lang {
	_ = "STUB: not implemented"
	return *new(Lang)
}

// DetectWithOptions detects the language and script of the given text with the provided options.
func DetectWithOptions(text string, options Options) Info {
	_ = "STUB: not implemented"
	return *new(Info)
}

func detectLangBaseOnScript(text string, options Options, script *unicode.RangeTable) (Lang, float64) {
	_ = "STUB: not implemented"
	return *new(Lang), 0
}

type langDistance struct {
	lang Lang
	dist int
}

func detectLangInProfiles(text string, options Options, langProfileList langProfileList) (Lang, float64) {
	_ = "STUB: not implemented"
	return *new(Lang), 0
}

//Skip non-whitelisted languages.

//skip blacklisted languages.

func calculateConfidence(langDistances []langDistance, trigrams map[string]int) (Lang, float64) {
	_ = "STUB: not implemented"
	return *new(Lang), 0
}

// If score1 is 0, score2 is 0 as well, because array is sorted.
// Therefore there is no language to return.

// If score2 is 0, return first language, to prevent division by zero in the rate formula.
// In this case confidence is calculated by another formula.
// At this point there are two options:
// * Text contains random characters that accidentally match trigrams of one of the languages
// * Text really matches one of the languages.
//
// Number 500.0 is based on experiments and common sense expectations.

// Hyperbola function. Everything that is above the function has confidence = 1.0
// If rate is below, confidence is calculated proportionally.
// Numbers 12.0 and 0.05 are obtained experimentally, so the function represents common sense.

func calculateDistance(langTrigrams []string, textTrigrams map[string]int) int {
	_ = "STUB: not implemented"
	return 0
}
