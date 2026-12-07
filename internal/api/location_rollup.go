package api

import (
	"cmp"
	"slices"
	"sort"

	"github.com/MarkoPoloResearchLab/loopaware/internal/ipgeo"
)

const (
	locationSourceMixedGeo           = "mixed_geo"
	locationSignalEdgeCountryUnknown = "edge_country_unresolved"
	maxLocationEdgePoints            = 10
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

// LocationArea identifies a counted country and optional first-level subdivision.
type LocationArea struct {
	Country string `json:"country"`
	Region  string `json:"region"`
}

// LocationEdgePointStat counts trusted observations at one coordinate pair.
type LocationEdgePointStat struct {
	LocationDistributionStat
	Areas []LocationArea
}

// LocationReport separates regional and context rows from the two map layers.
type LocationReport struct {
	Locations         []LocationDistributionStat
	CountryTotals     []LocationCountryTotal
	EdgePoints        []LocationEdgePointStat
	UsesIPGeolocation bool
}

type edgePointKey struct {
	latitude, longitude float64
}

type locationRollup struct {
	locations         map[string]*locationTally
	countries         map[string]*countryTally
	points            map[edgePointKey]*edgePointTally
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

type edgePointTally struct {
	locationTally
	areas map[LocationArea]struct{}
}

func (tally *locationTally) addObservation(source string, confidence int, visitor string, views int64) {
	if tally.sourceViews == nil {
		tally.sourceViews = make(map[string]int64)
	}
	tally.add(visitor, views)
	tally.sourceViews[source] += views
	tally.confidenceTotal += int64(confidence) * views
}

func (rollup *locationRollup) addRow(key string, stat LocationDistributionStat, source string, visitor string, views int64) {
	tally := rollup.locations[key]
	if tally == nil {
		tally = &locationTally{stat: stat}
		rollup.locations[key] = tally
	}
	tally.addObservation(source, stat.Confidence, visitor, views)
}

func (rollup *locationRollup) addVisit(signals visitLocationSignals, ipDatabase *ipgeo.Database, visitor string, views int64) error {
	edge, hasEdge := inferEdgeGeoLocation(signals)
	edgeArea, _ := ipgeo.CanonicalArea(edge.Country, edge.Region)
	countedArea, source, err := resolveLocationArea(edgeArea, ipDatabase, signals.IP)
	if err != nil {
		return err
	}
	hasPoint := hasEdge && edgeLocationHasCoordinates(signals.GeoLatitude, signals.GeoLongitude)
	if hasPoint {
		rollup.addPoint(edge, edgeArea, countedArea, visitor, views)
	}
	if countedArea.CountryCode != "" {
		rollup.usesIPGeolocation = rollup.usesIPGeolocation || source == locationSourceIPGeo
		rollup.addArea(countedArea, source, visitor, views)
		return nil
	}
	if hasPoint {
		row := LocationDistributionStat{
			Label: "Country unresolved", Source: locationSourceUnknown, Signal: locationSignalEdgeCountryUnknown,
		}
		rollup.addRow(locationBucketKey(row), row, locationSourceEdgeGeo, visitor, views)
		return nil
	}
	context := inferVisitLocationContext(signals)
	context.Latitude, context.Longitude = 0, 0
	rollup.addRow(locationBucketKey(context), context, context.Source, visitor, views)
	return nil
}

func resolveLocationArea(edgeArea ipgeo.CanonicalGeography, database *ipgeo.Database, address string) (ipgeo.CanonicalGeography, string, error) {
	if edgeArea.RegionCode != "" || database == nil {
		return edgeArea, locationSourceEdgeGeo, nil
	}
	ipLocation, found, err := database.Lookup(address)
	if err != nil {
		return ipgeo.CanonicalGeography{}, "", err
	}
	if found {
		ipArea, verified := ipgeo.CanonicalArea(ipLocation.CountryCode, ipLocation.Region)
		refinesEdgeCountry := ipArea.CountryCode == edgeArea.CountryCode && ipArea.RegionCode != ""
		if verified && (edgeArea.CountryCode == "" || refinesEdgeCountry) {
			return ipArea, locationSourceIPGeo, nil
		}
	}
	return edgeArea, locationSourceEdgeGeo, nil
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
	rollup.addRow(key, location, source, visitor, views)
}

func (rollup *locationRollup) addPoint(point LocationDistributionStat, edgeArea, countedArea ipgeo.CanonicalGeography, visitor string, views int64) {
	point.Country, point.Region = edgeArea.CountryCode, edgeArea.Region
	point.Confidence = locationConfidenceEdgeCoordinate
	if point.City != "" {
		point.Label = edgeLocationLabel(edgeArea.CountryName, edgeArea.Region, point.City, locationAnchor{}, false)
		point.Confidence = locationConfidenceEdgeExact
	} else if edgeArea.CountryCode != "" {
		point.Label = areaLabel(edgeArea)
	} else {
		point.Label = "Edge coordinates"
	}
	key := edgePointKey{latitude: point.Latitude, longitude: point.Longitude}
	tally := rollup.points[key]
	if tally == nil {
		tally = &edgePointTally{locationTally: locationTally{stat: point}}
		rollup.points[key] = tally
	} else if preferPointObservation(point, tally.stat) {
		tally.stat = point
	}
	tally.addObservation(point.Source, point.Confidence, visitor, views)
	if countedArea.CountryCode != "" {
		if tally.areas == nil {
			tally.areas = make(map[LocationArea]struct{})
		}
		tally.areas[LocationArea{Country: countedArea.CountryCode, Region: countedArea.Region}] = struct{}{}
	}
}

func preferPointObservation(candidate, current LocationDistributionStat) bool {
	if candidate.Confidence != current.Confidence {
		return candidate.Confidence > current.Confidence
	}
	if (candidate.Region != "") != (current.Region != "") {
		return candidate.Region != ""
	}
	if (candidate.Country != "") != (current.Country != "") {
		return candidate.Country != ""
	}
	return locationBucketKey(candidate) < locationBucketKey(current)
}

func (tally *locationTally) summary() LocationDistributionStat {
	row := tally.stat
	row.VisitCount = tally.views
	row.UniqueVisitorCount = int64(len(tally.visitors))
	row.Confidence = int((tally.confidenceTotal + tally.views/2) / tally.views)
	row.SourceCounts = make([]LocationSourceCount, 0, len(tally.sourceViews))
	for source, views := range tally.sourceViews {
		row.SourceCounts = append(row.SourceCounts, LocationSourceCount{Source: source, VisitCount: views})
	}
	slices.SortFunc(row.SourceCounts, func(left, right LocationSourceCount) int { return cmp.Compare(left.Source, right.Source) })
	if len(row.SourceCounts) > 1 {
		row.Source, row.Signal = locationSourceMixedGeo, ipgeo.AttributionURL
	}
	return row
}

func compareLocationRank(left, right LocationDistributionStat, order TrafficSort) int {
	countRank := cmp.Compare(order.count(right.VisitCount, right.UniqueVisitorCount), order.count(left.VisitCount, left.UniqueVisitorCount))
	if rank := cmp.Or(countRank, cmp.Compare(right.VisitCount, left.VisitCount)); rank != 0 {
		return rank
	}
	if order == TrafficSortPageViews {
		return cmp.Or(cmp.Compare(right.Confidence, left.Confidence), cmp.Compare(left.Label, right.Label))
	}
	return 0
}

func (rollup *locationRollup) summarizeLocations(limit int, order TrafficSort) []LocationDistributionStat {
	type rankedLocation struct {
		key string
		row LocationDistributionStat
	}
	ranked := make([]rankedLocation, 0, len(rollup.locations))
	for key, tally := range rollup.locations {
		ranked = append(ranked, rankedLocation{key: key, row: tally.summary()})
	}
	slices.SortFunc(ranked, func(left, right rankedLocation) int {
		return cmp.Or(compareLocationRank(left.row, right.row, order), cmp.Compare(left.key, right.key))
	})
	rows := make([]LocationDistributionStat, min(len(ranked), limit))
	for index := range rows {
		rows[index] = ranked[index].row
	}
	return rows
}

func (rollup *locationRollup) summarizePoints(order TrafficSort) []LocationEdgePointStat {
	points := make([]LocationEdgePointStat, 0, len(rollup.points))
	for _, tally := range rollup.points {
		areas := make([]LocationArea, 0, len(tally.areas))
		for area := range tally.areas {
			areas = append(areas, area)
		}
		slices.SortFunc(areas, func(left, right LocationArea) int {
			return cmp.Or(cmp.Compare(left.Country, right.Country), cmp.Compare(left.Region, right.Region))
		})
		points = append(points, LocationEdgePointStat{LocationDistributionStat: tally.summary(), Areas: areas})
	}
	slices.SortFunc(points, func(left, right LocationEdgePointStat) int {
		return cmp.Or(
			compareLocationRank(left.LocationDistributionStat, right.LocationDistributionStat, order),
			cmp.Compare(left.Latitude, right.Latitude),
			cmp.Compare(left.Longitude, right.Longitude),
		)
	})
	return points[:min(len(points), maxLocationEdgePoints)]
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
		Locations:         rollup.summarizeLocations(limit, sortOrder),
		CountryTotals:     countries,
		EdgePoints:        rollup.summarizePoints(sortOrder),
		UsesIPGeolocation: rollup.usesIPGeolocation,
	}
}
