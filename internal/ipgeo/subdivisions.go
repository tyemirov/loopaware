package ipgeo

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
	"golang.org/x/text/unicode/norm"
)

// CanonicalGeography identifies a recognized country and its optional first-level subdivision.
type CanonicalGeography struct {
	CountryCode string
	CountryName string
	RegionCode  string
	Region      string
}

// CanonicalArea resolves a country code and a country-scoped subdivision code or name.
// A recognized country always resolves, even when the subdivision is unknown or ambiguous.
func CanonicalArea(country, region string) (CanonicalGeography, bool) {
	countryRegion, err := language.ParseRegion(strings.TrimSpace(country))
	if err != nil || !countryRegion.IsCountry() {
		return CanonicalGeography{}, false
	}
	countryRegion = countryRegion.Canonicalize()
	countryCode := countryRegion.String()
	countryName := display.English.Regions().Name(countryRegion)
	if len(countryCode) != 2 || countryName == "" {
		return CanonicalGeography{}, false
	}
	area := CanonicalGeography{CountryCode: countryCode, CountryName: countryName}
	if region = strings.TrimSpace(region); region != "" {
		resolved := subdivisions.find(countryCode, region)
		area.RegionCode = resolved.code
		area.Region = resolved.name
	}
	return area, true
}

type subdivisionRecord struct {
	code           string
	firstLevelCode string
	name           string
}

type subdivision struct {
	code string
	name string
}

type subdivisionName struct {
	countryCode string
	name        string
}

type subdivisionIndex struct {
	codes map[string]subdivision
	names map[subdivisionName]subdivision
}

var dbIPSubdivisionAliases = [...]struct {
	firstLevelCode string
	name           string
}{
	{firstLevelCode: "DE-BE", name: "State of Berlin"},
	{firstLevelCode: "US-DC", name: "District of Columbia"},
}

var (
	foldGeographyName = cases.Fold()
	subdivisions      = indexSubdivisions()
)

func indexSubdivisions() subdivisionIndex {
	index := subdivisionIndex{
		codes: make(map[string]subdivision, len(subdivisionRecords)),
		names: make(map[subdivisionName]subdivision, len(subdivisionRecords)),
	}
	for _, record := range subdivisionRecords {
		if record.code == record.firstLevelCode {
			index.codes[record.code] = subdivision{code: record.code, name: record.name}
		}
	}
	for _, record := range subdivisionRecords {
		area := index.codes[record.firstLevelCode]
		index.codes[record.code] = area
		index.addName(record.code[:2], record.name, area)
	}
	for _, alias := range dbIPSubdivisionAliases {
		index.addName(alias.firstLevelCode[:2], alias.name, index.codes[alias.firstLevelCode])
	}
	return index
}

func (index subdivisionIndex) addName(countryCode, name string, area subdivision) {
	key := subdivisionName{countryCode: countryCode, name: normalizeSubdivisionName(name)}
	if existing, found := index.names[key]; found && existing != area {
		// A shared label is usable only when all matches lead to the same subdivision.
		index.names[key] = subdivision{}
		return
	}
	index.names[key] = area
}

func (index subdivisionIndex) find(countryCode, region string) subdivision {
	prefix := countryCode + "-"
	code := prefix + strings.TrimPrefix(strings.ToUpper(region), prefix)
	if area, found := index.codes[code]; found {
		return area
	}
	return index.names[subdivisionName{countryCode: countryCode, name: normalizeSubdivisionName(region)}]
}

func normalizeSubdivisionName(name string) string {
	words := strings.Map(func(character rune) rune {
		switch {
		case unicode.IsMark(character):
			return -1
		case unicode.IsLetter(character), unicode.IsDigit(character):
			return character
		default:
			return ' '
		}
	}, norm.NFD.String(foldGeographyName.String(name)))
	return strings.Join(strings.Fields(words), " ")
}
