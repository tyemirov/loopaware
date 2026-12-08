package api

import (
	"cmp"
	"slices"
	"sort"
	"strings"

	"github.com/MarkoPoloResearchLab/loopaware/internal/ipgeo"
)

const (
	locationSourceMixedGeo           = "mixed_geo"
	locationSignalEdgeCountryUnknown = "edge_country_unresolved"
	// The map shows the most-visited points only, independent of the row limit.
	maxLocationMapPoints = 10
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

// LocationMapPointStat counts trusted edge observations and IP city estimates at one coordinate pair.
type LocationMapPointStat struct {
	LocationDistributionStat
	Areas []LocationArea
}

// LocationReport separates regional and context rows from the two map layers.
type LocationReport struct {
	Locations         []LocationDistributionStat
	CountryTotals     []LocationCountryTotal
	Points            []LocationMapPointStat
	UsesIPGeolocation bool
}

type mapPointKey struct {
	latitude, longitude float64
}

type locationRollup struct {
	locations         map[string]*locationTally
	countries         map[string]*countryTally
	points            map[mapPointKey]*mapPointTally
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
	confidenceViews int64
}

type mapPointTally struct {
	locationTally
	areas map[LocationArea]struct{}
}

// addObservation counts views by source. IP estimates carry no confidence, so only
// other observations contribute to the row's confidence.
func (tally *locationTally) addObservation(source string, confidence int, visitor string, views int64) {
	if tally.sourceViews == nil {
		tally.sourceViews = make(map[string]int64)
	}
	tally.add(visitor, views)
	tally.sourceViews[source] += views
	if source != locationSourceIPGeo {
		tally.confidenceTotal += int64(confidence) * views
		tally.confidenceViews += views
	}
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
	geography, err := resolveVisitGeography(signals, ipDatabase)
	if err != nil {
		return err
	}
	switch {
	case geography.hasEdgePoint:
		rollup.addPoint(edgePointStat(geography.edge, geography.edgeArea), geography.area, visitor, views)
	case geography.hasIPCity():
		rollup.usesIPGeolocation = true
		rollup.addPoint(geography.ipCityStat(), geography.area, visitor, views)
	}
	if geography.area.CountryCode != "" {
		rollup.usesIPGeolocation = rollup.usesIPGeolocation || geography.areaSource == locationSourceIPGeo
		rollup.addArea(geography.area, geography.areaSource, visitor, views)
		return nil
	}
	if geography.hasEdgePoint {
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

// visitGeography is the one interpretation of a visit's location signals that the location report,
// the recent-visit log, and the traffic export share.
type visitGeography struct {
	edge         LocationDistributionStat
	hasEdge      bool
	hasEdgePoint bool
	edgeArea     ipgeo.CanonicalGeography
	// area is the counted area. An empty CountryCode means the visit has no resolved country.
	area       ipgeo.CanonicalGeography
	areaSource string
	// ipCity is the IP city estimate that agrees with the counted area, if any.
	ipCity ipgeo.Area
}

// resolveVisitGeography prefers trusted edge areas and coordinates. An IP estimate supplies the area
// when the edge gave no country, refines an edge country to a region, and supplies a city point only
// when the visit has no edge coordinates and the estimate agrees with the counted area and any edge city.
func resolveVisitGeography(signals visitLocationSignals, database *ipgeo.Database) (visitGeography, error) {
	edge, hasEdge := inferEdgeGeoLocation(signals)
	edgeArea, _ := ipgeo.CanonicalArea(edge.Country, edge.Region)
	geography := visitGeography{
		edge: edge, hasEdge: hasEdge, edgeArea: edgeArea, area: edgeArea, areaSource: locationSourceEdgeGeo,
		hasEdgePoint: hasEdge && edgeLocationHasCoordinates(signals.GeoLatitude, signals.GeoLongitude),
	}
	// Edge coordinates with an edge region leave nothing for an IP estimate to add.
	if database == nil || (geography.hasEdgePoint && edgeArea.RegionCode != "") {
		return geography, nil
	}
	estimate, found, err := database.Lookup(signals.IP)
	if err != nil {
		return visitGeography{}, err
	}
	ipArea, recognized := ipgeo.CanonicalArea(estimate.CountryCode, estimate.Region)
	if !found || !recognized {
		return geography, nil
	}
	refinesEdgeCountry := edgeArea.RegionCode == "" && ipArea.RegionCode != "" && ipArea.CountryCode == edgeArea.CountryCode
	if edgeArea.CountryCode == "" || refinesEdgeCountry {
		geography.area, geography.areaSource = ipArea, locationSourceIPGeo
	}
	agreesWithEdgeCity := edge.City == "" || strings.EqualFold(edge.City, estimate.City)
	if estimate.City != "" && !geography.hasEdgePoint && agreesWithEdgeCity && ipArea == geography.area {
		geography.ipCity = estimate
	}
	return geography, nil
}

func (geography visitGeography) hasIPCity() bool {
	return geography.ipCity.City != ""
}

// ipCityStat describes the IP city estimate with the counted area's canonical names.
func (geography visitGeography) ipCityStat() LocationDistributionStat {
	label := geography.ipCity.City + ", " + geography.area.CountryName
	if geography.area.Region != "" {
		label = geography.ipCity.City + ", " + geography.area.Region
	}
	return LocationDistributionStat{
		Label: label, Source: locationSourceIPGeo, Signal: ipgeo.AttributionURL,
		Country: geography.area.CountryCode, Region: geography.area.Region, City: geography.ipCity.City,
		Latitude: geography.ipCity.Latitude, Longitude: geography.ipCity.Longitude,
	}
}

// visitLocation is the per-visit interpretation shown in the recent-visit log and the traffic export.
// A city reported by the trusted edge keeps its edge evidence; an agreeing IP estimate only places it on the map.
func (geography visitGeography) visitLocation(signals visitLocationSignals) LocationDistributionStat {
	switch {
	case geography.hasIPCity() && geography.edge.City == "":
		return geography.ipCityStat()
	case geography.hasEdgePoint || (geography.hasEdge && (geography.edge.Region != "" || geography.edge.City != "")):
		return geography.edge
	case geography.areaSource == locationSourceIPGeo:
		return LocationDistributionStat{
			Label: areaLabel(geography.area), Source: locationSourceIPGeo, Signal: ipgeo.AttributionURL,
			Country: geography.area.CountryCode, Region: geography.area.Region,
		}
	case geography.hasEdge:
		return geography.edge
	}
	return inferVisitLocationContext(signals)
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

// edgePointStat describes trusted edge coordinates with the edge's canonical area.
func edgePointStat(point LocationDistributionStat, edgeArea ipgeo.CanonicalGeography) LocationDistributionStat {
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
	return point
}

func (rollup *locationRollup) addPoint(point LocationDistributionStat, countedArea ipgeo.CanonicalGeography, visitor string, views int64) {
	key := mapPointKey{latitude: point.Latitude, longitude: point.Longitude}
	tally := rollup.points[key]
	if tally == nil {
		tally = &mapPointTally{locationTally: locationTally{stat: point}}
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
	row.Confidence = 0
	if tally.confidenceViews > 0 {
		row.Confidence = int((tally.confidenceTotal + tally.confidenceViews/2) / tally.confidenceViews)
	}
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

func (rollup *locationRollup) summarizePoints(order TrafficSort) []LocationMapPointStat {
	points := make([]LocationMapPointStat, 0, len(rollup.points))
	for _, tally := range rollup.points {
		areas := make([]LocationArea, 0, len(tally.areas))
		for area := range tally.areas {
			areas = append(areas, area)
		}
		slices.SortFunc(areas, func(left, right LocationArea) int {
			return cmp.Or(cmp.Compare(left.Country, right.Country), cmp.Compare(left.Region, right.Region))
		})
		points = append(points, LocationMapPointStat{LocationDistributionStat: tally.summary(), Areas: areas})
	}
	slices.SortFunc(points, func(left, right LocationMapPointStat) int {
		return cmp.Or(
			compareLocationRank(left.LocationDistributionStat, right.LocationDistributionStat, order),
			cmp.Compare(left.Latitude, right.Latitude),
			cmp.Compare(left.Longitude, right.Longitude),
		)
	})
	return points[:min(len(points), maxLocationMapPoints)]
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
		Points:            rollup.summarizePoints(sortOrder),
		UsesIPGeolocation: rollup.usesIPGeolocation,
	}
}
