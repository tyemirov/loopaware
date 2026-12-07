package ipgeo_test

import (
	"testing"

	"github.com/MarkoPoloResearchLab/loopaware/internal/ipgeo"
)

func TestCanonicalArea(t *testing.T) {
	california := ipgeo.CanonicalGeography{CountryCode: "US", CountryName: "United States", RegionCode: "US-CA", Region: "California"}
	scotland := ipgeo.CanonicalGeography{CountryCode: "GB", CountryName: "United Kingdom", RegionCode: "GB-SCT", Region: "Scotland"}
	ileDeFrance := ipgeo.CanonicalGeography{CountryCode: "FR", CountryName: "France", RegionCode: "FR-IDF", Region: "Île-de-France"}
	canada := ipgeo.CanonicalGeography{CountryCode: "CA", CountryName: "Canada"}
	iran := ipgeo.CanonicalGeography{CountryCode: "IR", CountryName: "Iran"}
	tests := []struct {
		name    string
		country string
		region  string
		want    ipgeo.CanonicalGeography
	}{
		{name: "country scoped California code", country: "US", region: "CA", want: california},
		{name: "full California code", country: "US", region: "US-CA", want: california},
		{name: "alpha-3 country and mixed-case label", country: " usa ", region: " cALiForNiA ", want: california},
		{name: "alpha-3 country and Scottish label", country: "GBR", region: "Scotland", want: scotland},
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
