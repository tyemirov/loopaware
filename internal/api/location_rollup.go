package api

import (
	"sort"

	"github.com/MarkoPoloResearchLab/loopaware/internal/ipgeo"
)

const (
	locationSourceMixedGeo = "mixed_geo"
	maxLocationEdgePoints  = 10
)

// LocationSourceCount counts the page views supported by one source within a row.
type LocationSourceCount struct {
	Source     string `json:"source"`
	VisitCount int64  `json:"visit_count"`
}

// LocationCountryTotal is an inclusive country count across every subdivision.
type LocationCountryTotal struct {
	Country            string `json:"country"`
	Label              string `json:"label"`
	VisitCount         int64  `json:"visit_count"`
	UniqueVisitorCount int64  `json:"unique_visitor_count"`
}

// LocationReport separates regional and context rows from the two map layers.
type LocationReport struct {
	Locations         []LocationDistributionStat
	CountryTotals     []LocationCountryTotal
	EdgePoints        []LocationDistributionStat
	UsesIPGeolocation bool
}

type edgePointKey struct {
	country, region, city string
	latitude, longitude   float64
}

type locationRollup struct {
	locations         map[string]*locationTally
	countries         map[string]*countryTally
	points            map[edgePointKey]*locationTally
	usesIPGeolocation bool
}

type locationCounts struct {
	views    int64
	visitors map[string]struct{}
}

func (counts *locationCounts) add(visitor string, views int64) {
	counts.views += views
	if visitor != "" {
		if counts.visitors == nil {
			counts.visitors = make(map[string]struct{})
		}
		counts.visitors[visitor] = struct{}{}
	}
}

type countryTally struct {
	label string
	locationCounts
}

type locationTally struct {
	stat LocationDistributionStat
	locationCounts
	sourceViews     map[string]int64
	confidenceTotal int64
}

func addLocationTally[Key comparable](rows map[Key]*locationTally, key Key, stat LocationDistributionStat, source string, visitor string, views int64) {
	tally := rows[key]
	if tally == nil {
		tally = &locationTally{stat: stat, sourceViews: make(map[string]int64)}
		rows[key] = tally
	}
	if stat.Signal < tally.stat.Signal {
		tally.stat.Signal = stat.Signal
	}
	tally.add(visitor, views)
	tally.sourceViews[source] += views
	tally.confidenceTotal += int64(stat.Confidence) * views
}

func (rollup *locationRollup) addVisit(signals visitLocationSignals, ipDatabase *ipgeo.Database, visitor string, views int64) error {
	edge, hasEdge := inferEdgeGeoLocation(signals)
	edgeArea, hasEdgeCountry := ipgeo.CanonicalArea(edge.Country, edge.Region)
	if hasEdge && edgeLocationHasCoordinates(signals.GeoLatitude, signals.GeoLongitude) {
		rollup.addPoint(edge, edgeArea, visitor, views)
	}
	if edgeArea.RegionCode != "" {
		rollup.addArea(edgeArea, locationSourceEdgeGeo, visitor, views)
		return nil
	}
	if ipDatabase != nil {
		ipLocation, found, err := ipDatabase.Lookup(signals.IP)
		if err != nil {
			return err
		}
		if found {
			ipArea, verified := ipgeo.CanonicalArea(ipLocation.CountryCode, ipLocation.Region)
			refinesEdgeCountry := ipArea.CountryCode == edgeArea.CountryCode && ipArea.RegionCode != ""
			if verified && (!hasEdgeCountry || refinesEdgeCountry) {
				rollup.usesIPGeolocation = true
				rollup.addArea(ipArea, locationSourceIPGeo, visitor, views)
				return nil
			}
		}
	}
	if hasEdgeCountry {
		rollup.addArea(edgeArea, locationSourceEdgeGeo, visitor, views)
		return nil
	}
	context := inferVisitLocationContext(signals)
	context.Latitude, context.Longitude = 0, 0
	addLocationTally(rollup.locations, locationBucketKey(context), context, context.Source, visitor, views)
	return nil
}

func areaLabel(area ipgeo.CanonicalGeography) string {
	if area.Region == "" {
		return area.CountryName
	}
	return area.Region + ", " + area.CountryName
}

func (rollup *locationRollup) addArea(area ipgeo.CanonicalGeography, source string, visitor string, views int64) {
	country := rollup.countries[area.CountryCode]
	if country == nil {
		country = &countryTally{label: area.CountryName}
		rollup.countries[area.CountryCode] = country
	}
	country.add(visitor, views)
	location := LocationDistributionStat{
		Label: areaLabel(area), Source: source, Signal: locationSourceEdgeGeo, Country: area.CountryCode, Region: area.Region,
	}
	if source == locationSourceIPGeo {
		location.Signal = ipgeo.AttributionURL
	}
	key := "area\x00" + area.CountryCode + "\x00" + area.RegionCode
	addLocationTally(rollup.locations, key, location, source, visitor, views)
}

func (rollup *locationRollup) addPoint(point LocationDistributionStat, area ipgeo.CanonicalGeography, visitor string, views int64) {
	point.Country, point.Region = area.CountryCode, area.Region
	point.Confidence = locationConfidenceEdgeCoordinate
	if point.City != "" {
		point.Label = edgeLocationLabel(area.CountryName, area.Region, point.City, locationAnchor{}, false)
		point.Confidence = locationConfidenceEdgeExact
	} else if area.CountryCode != "" {
		point.Label = areaLabel(area)
	} else {
		point.Label = "Edge coordinates"
	}
	key := edgePointKey{country: area.CountryCode, region: area.RegionCode, city: point.City, latitude: point.Latitude, longitude: point.Longitude}
	addLocationTally(rollup.points, key, point, locationSourceEdgeGeo, visitor, views)
}

func summarizeLocationTallies[Key comparable](tallies map[Key]*locationTally, sortOrder TrafficSort, limit int) []LocationDistributionStat {
	rows := make([]LocationDistributionStat, 0, len(tallies))
	for _, tally := range tallies {
		row := tally.stat
		row.VisitCount = tally.views
		row.UniqueVisitorCount = int64(len(tally.visitors))
		row.Confidence = int((tally.confidenceTotal + tally.views/2) / tally.views)
		row.SourceCounts = make([]LocationSourceCount, 0, len(tally.sourceViews))
		for source, views := range tally.sourceViews {
			row.SourceCounts = append(row.SourceCounts, LocationSourceCount{Source: source, VisitCount: views})
		}
		sort.Slice(row.SourceCounts, func(left, right int) bool { return row.SourceCounts[left].Source < row.SourceCounts[right].Source })
		if row.Country != "" && len(row.SourceCounts) > 1 {
			row.Source, row.Signal = locationSourceMixedGeo, ipgeo.AttributionURL
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(left, right int) bool {
		leftRow, rightRow := rows[left], rows[right]
		leftCount := sortOrder.count(leftRow.VisitCount, leftRow.UniqueVisitorCount)
		rightCount := sortOrder.count(rightRow.VisitCount, rightRow.UniqueVisitorCount)
		if leftCount != rightCount {
			return leftCount > rightCount
		}
		if leftRow.VisitCount != rightRow.VisitCount {
			return leftRow.VisitCount > rightRow.VisitCount
		}
		if sortOrder == TrafficSortPageViews && leftRow.Confidence != rightRow.Confidence {
			return leftRow.Confidence > rightRow.Confidence
		}
		if leftRow.Label != rightRow.Label {
			return leftRow.Label < rightRow.Label
		}
		leftKey, rightKey := locationBucketKey(leftRow), locationBucketKey(rightRow)
		if leftKey != rightKey {
			return leftKey < rightKey
		}
		if leftRow.Latitude != rightRow.Latitude {
			return leftRow.Latitude < rightRow.Latitude
		}
		return leftRow.Longitude < rightRow.Longitude
	})
	return rows[:min(len(rows), limit)]
}

func (rollup *locationRollup) report(limit int, sortOrder TrafficSort) LocationReport {
	countries := make([]LocationCountryTotal, 0, len(rollup.countries))
	for code, tally := range rollup.countries {
		countries = append(countries, LocationCountryTotal{
			Country: code, Label: tally.label, VisitCount: tally.views, UniqueVisitorCount: int64(len(tally.visitors)),
		})
	}
	sort.Slice(countries, func(left, right int) bool {
		if countries[left].VisitCount != countries[right].VisitCount {
			return countries[left].VisitCount > countries[right].VisitCount
		}
		return countries[left].Country < countries[right].Country
	})
	return LocationReport{
		Locations:         summarizeLocationTallies(rollup.locations, sortOrder, limit),
		CountryTotals:     countries,
		EdgePoints:        summarizeLocationTallies(rollup.points, sortOrder, maxLocationEdgePoints),
		UsesIPGeolocation: rollup.usesIPGeolocation,
	}
}
