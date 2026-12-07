package ipgeo_test

import (
	"testing"

	"github.com/MarkoPoloResearchLab/loopaware/internal/ipgeo"
)

func TestCanonicalArea(t *testing.T) {
	california := ipgeo.CanonicalGeography{CountryCode: "US", CountryName: "United States", RegionCode: "US-CA", Region: "California"}
	washingtonDC := ipgeo.CanonicalGeography{CountryCode: "US", CountryName: "United States", RegionCode: "US-DC", Region: "Washington DC"}
	berlin := ipgeo.CanonicalGeography{CountryCode: "DE", CountryName: "Germany", RegionCode: "DE-BE", Region: "Berlin"}
	scotland := ipgeo.CanonicalGeography{CountryCode: "GB", CountryName: "United Kingdom", RegionCode: "GB-SCT", Region: "Scotland"}
	ileDeFrance := ipgeo.CanonicalGeography{CountryCode: "FR", CountryName: "France", RegionCode: "FR-IDF", Region: "Île-de-France"}
	canada := ipgeo.CanonicalGeography{CountryCode: "CA", CountryName: "Canada"}
	iran := ipgeo.CanonicalGeography{CountryCode: "IR", CountryName: "Iran"}
	germany := ipgeo.CanonicalGeography{CountryCode: "DE", CountryName: "Germany"}
	unitedStates := ipgeo.CanonicalGeography{CountryCode: "US", CountryName: "United States"}
	tests := []struct {
		name    string
		country string
		region  string
		want    ipgeo.CanonicalGeography
	}{
		{name: "country scoped California code", country: "US", region: "CA", want: california},
		{name: "full California code", country: "US", region: "US-CA", want: california},
		{name: "alpha-3 country and mixed-case label", country: " usa ", region: " cALiForNiA ", want: california},
		{name: "DB-IP District of Columbia label", country: "US", region: "District of Columbia", want: washingtonDC},
		{name: "CLDR Washington DC label", country: "US", region: "Washington DC", want: washingtonDC},
		{name: "DB-IP State of Berlin label", country: "DE", region: "State of Berlin", want: berlin},
		{name: "CLDR Berlin label", country: "DE", region: "Berlin", want: berlin},
		{name: "District of Columbia alias belongs to the US", country: "DE", region: "District of Columbia", want: germany},
		{name: "State of Berlin alias belongs to Germany", country: "US", region: "State of Berlin", want: unitedStates},
		{name: "unverified prefixed label keeps the country", country: "US", region: "State of California", want: unitedStates},
		{name: "alpha-3 country and Scottish label", country: "GBR", region: "Scotland", want: scotland},
		{name: "country-only alias resolves to canonical country", country: "UK", want: ipgeo.CanonicalGeography{CountryCode: "GB", CountryName: "United Kingdom"}},
		{name: "country alias and Scottish label", country: " uk ", region: "Scotland", want: scotland},
		{name: "country alias and full Scottish code", country: "UK", region: "GB-SCT", want: scotland},
		{name: "Scottish child code rolls up", country: "GB", region: "gb-edh", want: scotland},
		{name: "Scottish child label rolls up", country: "GB", region: "Edinburgh", want: scotland},
		{name: "diacritics and separators normalize", country: "FR", region: " ile  de–France ", want: ileDeFrance},
		{name: "unknown subdivision keeps the country", country: "CA", region: "CA", want: canada},
		{name: "another country's subdivision keeps the country", country: "CA", region: "US-CA", want: canada},
		{name: "ambiguous normalized name keeps the country", country: "IR", region: "Markazi", want: iran},
		{name: "ambiguous label still accepts the exact code", country: "IR", region: "IR-22", want: ipgeo.CanonicalGeography{CountryCode: "IR", CountryName: "Iran", RegionCode: "IR-22", Region: "Markazi"}},
		{name: "valid country without subdivisions", country: "AQ", want: ipgeo.CanonicalGeography{CountryCode: "AQ", CountryName: "Antarctica"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := ipgeo.CanonicalArea(test.country, test.region)
			if !ok || got != test.want {
				t.Errorf("CanonicalArea(%q, %q) = %+v, %t; want %+v, true", test.country, test.region, got, ok, test.want)
			}
		})
	}
}

func TestCanonicalAreaRejectsUnknownCountry(t *testing.T) {
	for _, country := range []string{"", "ZZ", "XX", "T1", "001", "QQQ"} {
		t.Run(country, func(t *testing.T) {
			got, ok := ipgeo.CanonicalArea(country, "California")
			if ok || got != (ipgeo.CanonicalGeography{}) {
				t.Errorf("CanonicalArea(%q, California) = %+v, %t; want empty area, false", country, got, ok)
			}
		})
	}
}
