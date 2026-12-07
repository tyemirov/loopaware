package api_test

import (
	"encoding/csv"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/MarkoPoloResearchLab/loopaware/internal/api"
	"github.com/MarkoPoloResearchLab/loopaware/internal/ipgeo"
	"github.com/MarkoPoloResearchLab/loopaware/internal/model"
	"github.com/MarkoPoloResearchLab/loopaware/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestTrafficIdentityTimezoneContextStaysOutOfLocations(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := insertSite(testingT, harness.database, "Timezone context", testVisitOrigin, testUserEmailAddress)
	provider := api.NewDatabaseSiteStatisticsProvider(harness.database).WithIPGeolocation(geolocationFixture(testingT))
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testVisitOrigin, nil, provider, nil)
	collector := api.NewPublicHandlers(harness.database, zap.NewNop(), nil, nil, nil, nil, false, testVisitOrigin, "traffic-geolocation-test", nil, api.VisitCollectionPolicy{})
	router := gin.New()
	router.Use(func(context *gin.Context) {
		context.Request.RemoteAddr = "9.9.9.9:43000"
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})
	})
	router.GET(testVisitPath, collector.CollectVisit)
	router.GET("/api/sites/:id/visits/locations", handlers.LocationDistribution)
	router.GET("/api/sites/:id/visits/export", handlers.ExportTraffic)
	server := httptest.NewServer(router)
	testingT.Cleanup(server.Close)

	query := url.Values{
		"site_id": {site.ID}, "url": {testVisitOriginPage}, "visitor_id": {storage.NewID()},
		"timezone": {"America/New_York"}, "timezone_role": {"context"},
	}
	request, err := http.NewRequest(http.MethodGet, server.URL+testVisitPath+"?"+query.Encode(), nil)
	require.NoError(testingT, err)
	request.Header.Set("Origin", testVisitOrigin)
	response, err := server.Client().Do(request)
	require.NoError(testingT, err)
	require.NoError(testingT, response.Body.Close())
	require.Equal(testingT, http.StatusOK, response.StatusCode)

	visitReport := server.URL + "/api/sites/" + site.ID + "/visits/"
	response, err = server.Client().Get(visitReport + "locations?interval=all")
	require.NoError(testingT, err)
	require.Equal(testingT, http.StatusOK, response.StatusCode)
	var locations api.LocationDistributionResponse
	require.NoError(testingT, json.NewDecoder(response.Body).Decode(&locations))
	require.NoError(testingT, response.Body.Close())
	require.Len(testingT, locations.Locations, 1)
	require.Equal(testingT, "unknown", locations.Locations[0].Source)
	require.Empty(testingT, locations.CountryTotals)
	require.Empty(testingT, locations.EdgePoints)
	response, err = server.Client().Get(visitReport + "export?interval=all")
	require.NoError(testingT, err)
	require.Equal(testingT, http.StatusOK, response.StatusCode)
	rows, err := csv.NewReader(response.Body).ReadAll()
	require.NoError(testingT, err)
	require.NoError(testingT, response.Body.Close())
	require.Len(testingT, rows, 2)
	require.Contains(testingT, rows[1], "America/New_York", "The browser timezone is retained in the export")
	require.NotContains(testingT, rows[1], "New York", "A context-only timezone does not produce a geographic estimate")

	query.Del("timezone")
	request, err = http.NewRequest(http.MethodGet, server.URL+testVisitPath+"?"+query.Encode(), nil)
	require.NoError(testingT, err)
	request.Header.Set("Origin", testVisitOrigin)
	response, err = server.Client().Do(request)
	require.NoError(testingT, err)
	require.NoError(testingT, response.Body.Close())
	require.Equal(testingT, http.StatusBadRequest, response.StatusCode)
}

func TestTrafficIdentityMalformedLocaleHints(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := insertSite(testingT, harness.database, "Locale hints", testVisitOrigin, testUserEmailAddress)
	collector := api.NewPublicHandlers(harness.database, zap.NewNop(), nil, nil, nil, nil, false, testVisitOrigin, "traffic-locale-test", nil, api.VisitCollectionPolicy{})
	router := gin.New()
	router.Use(api.RequestRecovery(zap.NewNop()), func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})
	})
	router.GET(testVisitPath, collector.CollectVisit)
	router.GET("/api/sites/:id/visits/stats", harness.handlers.VisitStats)
	router.GET("/api/sites/:id/visits/locations", harness.handlers.LocationDistribution)
	router.GET("/api/sites/:id/visits/export", harness.handlers.ExportTraffic)
	server := httptest.NewServer(router)
	testingT.Cleanup(server.Close)

	testingT.Run("stored hint", func(testingT *testing.T) {
		visit := model.SiteVisit{
			ID: storage.NewID(), SiteID: site.ID, URL: testVisitOriginPage, Path: "/page",
			IP: "9.9.9.9", Locale: "-_-", VisitorID: storage.NewID(), OccurredAt: time.Now().UTC(),
		}
		require.NoError(testingT, harness.database.Create(&visit).Error)
		reportURL := server.URL + "/api/sites/" + site.ID + "/visits/"

		response, err := server.Client().Get(reportURL + "stats?interval=all")
		require.NoError(testingT, err)
		defer response.Body.Close()
		require.Equal(testingT, http.StatusOK, response.StatusCode)
		var stats api.VisitStatsResponse
		require.NoError(testingT, json.NewDecoder(response.Body).Decode(&stats))
		require.EqualValues(testingT, 1, stats.VisitCount)
		require.Len(testingT, stats.TopPages, 1)
		require.Len(testingT, stats.RecentVisits, 1)
		require.Equal(testingT, "Unknown", stats.RecentVisits[0].Country)

		response, err = server.Client().Get(reportURL + "locations?interval=all")
		require.NoError(testingT, err)
		defer response.Body.Close()
		require.Equal(testingT, http.StatusOK, response.StatusCode)
		var locations api.LocationDistributionResponse
		require.NoError(testingT, json.NewDecoder(response.Body).Decode(&locations))
		require.Len(testingT, locations.Locations, 1)
		require.Equal(testingT, "unknown", locations.Locations[0].Source)

		response, err = server.Client().Get(reportURL + "export?interval=all")
		require.NoError(testingT, err)
		defer response.Body.Close()
		require.Equal(testingT, http.StatusOK, response.StatusCode)
		rows, err := csv.NewReader(response.Body).ReadAll()
		require.NoError(testingT, err)
		require.Len(testingT, rows, 2)
		require.Contains(testingT, rows[1], "Unknown location")
	})

	for _, scenario := range []struct{ name, locale, header, stored string }{
		{name: "invalid query hint", locale: "-_-", header: "fr-CA"},
		{name: "invalid header hint", header: "-_-;q=1,en-US;q=0.8"},
		{name: "script and region", locale: "ZH_hans_cn", stored: "zh-Hans-CN"},
		{name: "numeric region", header: "ES-419,es;q=0.8", stored: "es-419"},
		{name: "long valid locale", locale: "en-US-u-ca-gregory-co-standard-nu-latn", stored: "en-US"},
	} {
		testingT.Run(scenario.name, func(testingT *testing.T) {
			visitorID := storage.NewID()
			query := url.Values{"site_id": {site.ID}, "url": {testVisitOriginPage}, "visitor_id": {visitorID}}
			if scenario.locale != "" {
				query.Set("locale", scenario.locale)
			}
			request, err := http.NewRequest(http.MethodGet, server.URL+testVisitPath+"?"+query.Encode(), nil)
			require.NoError(testingT, err)
			request.Header.Set("Origin", testVisitOrigin)
			request.Header.Set("Accept-Language", scenario.header)
			response, err := server.Client().Do(request)
			require.NoError(testingT, err)
			require.NoError(testingT, response.Body.Close())
			require.Equal(testingT, http.StatusOK, response.StatusCode)
			var stored model.SiteVisit
			require.NoError(testingT, harness.database.Where(&model.SiteVisit{VisitorID: visitorID}).Take(&stored).Error)
			require.Equal(testingT, scenario.stored, stored.Locale)
		})
	}
}

func TestTrafficIdentityIPGeolocationEnrichesHistoricalVisits(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	require.NoError(testingT, harness.database.Migrator().DropColumn(&model.SiteVisit{}, "TimezoneContextOnly"))
	site := insertSite(testingT, harness.database, "Historical geolocation", testVisitOrigin, testUserEmailAddress)
	otherSite := insertSite(testingT, harness.database, "Other traffic", "https://other.example", testAdminEmailAddress)
	visitor := storage.NewID()
	now := time.Now().UTC()
	for _, visit := range []model.SiteVisit{
		{SiteID: site.ID, IP: "8.8.8.8", VisitorID: visitor, Timezone: "Europe/London", OccurredAt: now.AddDate(0, 0, -75)},
		{SiteID: site.ID, IP: "8.8.8.8", VisitorID: visitor, Timezone: "Europe/London", OccurredAt: now.AddDate(0, 0, -85)},
		{SiteID: site.ID, IP: "::ffff:8.8.8.8", VisitorID: visitor, Locale: "en-GB", OccurredAt: now},
		{SiteID: site.ID, IP: "2606:4700::1234", VisitorID: storage.NewID(), OccurredAt: now},
		{SiteID: site.ID, IP: "8.8.8.8", VisitorID: storage.NewID(), IsBot: true, OccurredAt: now},
		{SiteID: otherSite.ID, IP: "8.8.8.8", VisitorID: storage.NewID(), OccurredAt: now},
		{SiteID: site.ID, IP: "100.64.0.1", VisitorID: storage.NewID(), OccurredAt: now},
		{SiteID: site.ID, IP: "8.8.8.8", VisitorID: visitor, GeoSource: "cloudflare", GeoCountry: "US", OccurredAt: now},
		{SiteID: site.ID, IP: "8.8.8.8", VisitorID: storage.NewID(), GeoSource: "cloudflare", GeoCountry: "GB", OccurredAt: now},
		{SiteID: site.ID, IP: "8.8.8.8", VisitorID: storage.NewID(), GeoSource: "cloudflare", GeoCountry: "GB", GeoCity: "London", GeoLatitude: 51.5, GeoLongitude: -0.12, OccurredAt: now},
	} {
		visit.ID = storage.NewID()
		visit.URL = testVisitOriginPage
		visit.Path = "/page"
		require.NoError(testingT, harness.database.Omit("TimezoneContextOnly").Create(&visit).Error)
	}
	require.NoError(testingT, storage.AutoMigrate(harness.database))
	database := geolocationFixture(testingT)
	provider := api.NewDatabaseSiteStatisticsProvider(harness.database).WithIPGeolocation(database)
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testVisitOrigin, nil, provider, nil)
	router := gin.New()
	router.Use(func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})
	})
	router.GET("/api/sites/:id/visits/locations", handlers.LocationDistribution)
	router.GET("/api/sites/:id/visits/stats", handlers.VisitStats)
	router.GET("/api/sites/:id/visits/export", handlers.ExportTraffic)
	server := httptest.NewServer(router)
	testingT.Cleanup(server.Close)

	getReport := func(path string) *http.Response {
		response, err := server.Client().Get(server.URL + "/api/sites/" + site.ID + "/visits/" + path)
		require.NoError(testingT, err)
		require.Equal(testingT, http.StatusOK, response.StatusCode)
		testingT.Cleanup(func() { response.Body.Close() })
		return response
	}
	var all api.LocationDistributionResponse
	require.NoError(testingT, json.NewDecoder(getReport("locations?interval=all").Body).Decode(&all))
	require.Len(testingT, all.Locations, 4)
	require.Equal(testingT, api.LocationPoint{
		Label: "California, United States", Source: "ip_geo", Signal: ipgeo.AttributionURL, Country: "US", Region: "California", VisitCount: 4, UniqueVisitorCount: 1,
		SourceCounts: []api.LocationSourceCount{{Source: "ip_geo", VisitCount: 4}},
	}, all.Locations[0])
	require.Contains(testingT, all.Locations, api.LocationPoint{
		Label: "Canada", Source: "ip_geo", Signal: ipgeo.AttributionURL, Country: "CA", VisitCount: 1, UniqueVisitorCount: 1,
		SourceCounts: []api.LocationSourceCount{{Source: "ip_geo", VisitCount: 1}},
	})
	var recent api.LocationDistributionResponse
	require.NoError(testingT, json.NewDecoder(getReport("locations?interval=7days").Body).Decode(&recent))
	require.Len(testingT, recent.Locations, 4)
	require.Contains(testingT, recent.Locations, api.LocationPoint{
		Label: "United Kingdom", Source: "edge_geo", Signal: "edge_geo", Country: "GB", VisitCount: 2, UniqueVisitorCount: 2,
		SourceCounts: []api.LocationSourceCount{{Source: "edge_geo", VisitCount: 2}},
	}, "Conflicting IP evidence preserves the trusted edge country")
	require.Len(testingT, recent.EdgePoints, 1)
	require.Equal(testingT, "London", recent.EdgePoints[0].City)
	require.Equal(testingT, "GB", recent.EdgePoints[0].Country)
	var limited api.LocationDistributionResponse
	require.NoError(testingT, json.NewDecoder(getReport("locations?interval=all&limit=1&sort=unique_visitors").Body).Decode(&limited))
	require.Len(testingT, limited.Locations, 1)
	require.Equal(testingT, "edge_geo", limited.Locations[0].Source)
	require.True(testingT, limited.UsesIPGeolocation, "Complete country totals use IP estimates outside the visible region limit")
	require.NoError(testingT, json.NewDecoder(getReport("locations?interval=all&limit=1&sort=page_views").Body).Decode(&limited))
	require.Equal(testingT, "US", limited.Locations[0].Country)
	require.Len(testingT, limited.EdgePoints, 1)
	require.Equal(testingT, "GB", limited.EdgePoints[0].Country, "An edge point stays available outside the visible region limit")
	var stats api.VisitStatsResponse
	require.NoError(testingT, json.NewDecoder(getReport("stats?interval=all").Body).Decode(&stats))
	require.Len(testingT, stats.RecentVisits, 6)
	countries := make(map[string]string, len(stats.RecentVisits))
	for _, entry := range stats.RecentVisits {
		countries[entry.IP] = entry.Country
	}
	require.Equal(testingT, "US", countries["::ffff:8.8.8.8"])
	require.Equal(testingT, "CA", countries["2606:4700::1234"])
	require.Equal(testingT, "Unknown", countries["100.64.0.1"])
	rows, err := csv.NewReader(getReport("export?interval=all").Body).ReadAll()
	require.NoError(testingT, err)
	require.Len(testingT, rows, 9)
	historical := rows[len(rows)-1]
	require.Contains(testingT, historical, "Europe/London")
	require.Contains(testingT, historical, "California, United States")
	require.Contains(testingT, historical, ipgeo.AttributionURL)
	require.Empty(testingT, historical[len(historical)-1], "An IP estimate has no confidence score")
}

func TestTrafficIdentityLocationRollup(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := insertSite(testingT, harness.database, "Location rollup", testVisitOrigin, testUserEmailAddress)
	otherSite := insertSite(testingT, harness.database, "Other location rollup", "https://other.example", testUserEmailAddress)
	visitorA, visitorB := storage.NewID(), storage.NewID()
	now := time.Now().UTC()
	for _, visit := range []model.SiteVisit{
		{SiteID: site.ID, VisitorID: visitorA, IP: "8.8.8.8", GeoSource: "cloudflare", GeoCountry: "USA"},
		{SiteID: site.ID, VisitorID: visitorA, IP: "8.8.8.9", GeoSource: "cloudflare", GeoCountry: "USA", GeoRegion: "US-CA", GeoCity: "San Francisco", GeoLatitude: 37.7749, GeoLongitude: -122.4194},
		{SiteID: site.ID, VisitorID: visitorB, IP: "8.8.8.8", GeoSource: "cloudflare", GeoCountry: "US", GeoRegion: "CA", GeoCity: "Los Angeles", GeoLatitude: 34.0522, GeoLongitude: -118.2437},
		{SiteID: site.ID, VisitorID: visitorA, IP: "8.8.8.8", GeoSource: "cloudflare", GeoCountry: "US", GeoRegion: "NY"},
		{SiteID: site.ID, VisitorID: visitorA, IP: "2606:4700::1234"},
		{SiteID: site.ID, IP: "8.8.8.8"},
		{SiteID: site.ID, VisitorID: visitorB, IP: "192.168.0.1", Timezone: "Europe/London", Locale: "en-GB"},
		{SiteID: site.ID, VisitorID: storage.NewID(), IP: "8.8.8.8", IsBot: true},
		{SiteID: otherSite.ID, VisitorID: storage.NewID(), IP: "8.8.8.8"},
	} {
		visit.ID, visit.URL, visit.Path, visit.OccurredAt = storage.NewID(), testVisitOriginPage, "/page", now
		require.NoError(testingT, harness.database.Create(&visit).Error)
	}
	provider := api.NewDatabaseSiteStatisticsProvider(harness.database).WithIPGeolocation(geolocationFixture(testingT))
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testVisitOrigin, nil, provider, nil)
	router := gin.New()
	router.Use(func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})
	})
	router.GET("/api/sites/:id/visits/locations", handlers.LocationDistribution)
	router.GET("/api/sites/:id/visits/stats", handlers.VisitStats)
	server := httptest.NewServer(router)
	testingT.Cleanup(server.Close)
	readReport := func(path string, output any) {
		testingT.Helper()
		response, err := server.Client().Get(server.URL + "/api/sites/" + site.ID + "/visits/" + path)
		require.NoError(testingT, err)
		defer response.Body.Close()
		require.Equal(testingT, http.StatusOK, response.StatusCode)
		require.NoError(testingT, json.NewDecoder(response.Body).Decode(output))
	}
	fixture, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "location-rollup.json"))
	require.NoError(testingT, err)
	var expected map[string]json.RawMessage
	require.NoError(testingT, json.Unmarshal(fixture, &expected))
	for _, sortOrder := range []string{"page_views", "unique_visitors"} {
		var actual map[string]json.RawMessage
		readReport("locations?interval=all&limit=1&sort="+sortOrder, &actual)
		for _, field := range []string{"country_totals", "locations", "edge_points", "uses_ip_geolocation"} {
			require.NotEmpty(testingT, actual[field], field)
			require.JSONEq(testingT, string(expected[field]), string(actual[field]), field)
		}
	}
	var stats api.VisitStatsResponse
	readReport("stats?interval=all", &stats)
	require.EqualValues(testingT, 7, stats.VisitCount)
	require.EqualValues(testingT, 2, stats.UniqueVisitorCount)

	for _, partialEdge := range []model.SiteVisit{
		{IP: "2606:4700::1234", GeoCity: "Toronto", GeoLatitude: 43.6532, GeoLongitude: -79.3832},
		{IP: "8.8.8.8", GeoCountry: "US", GeoRegion: "Unrecognized subdivision"},
	} {
		partialEdge.ID, partialEdge.SiteID, partialEdge.VisitorID = storage.NewID(), site.ID, visitorA
		partialEdge.URL, partialEdge.Path, partialEdge.OccurredAt, partialEdge.GeoSource = testVisitOriginPage, "/page", now, "cloudflare"
		require.NoError(testingT, harness.database.Create(&partialEdge).Error)
	}
	var partial api.LocationDistributionResponse
	readReport("locations?interval=all&limit=1", &partial)
	require.Len(testingT, partial.EdgePoints, 3)
	require.Contains(testingT, partial.EdgePoints, api.LocationEdgePoint{
		LocationPoint: api.LocationPoint{
			Label: "Toronto", Source: "edge_geo", Signal: "cloudflare:Toronto", City: "Toronto",
			Latitude: 43.6532, Longitude: -79.3832, Confidence: 95, VisitCount: 1, UniqueVisitorCount: 1,
			SourceCounts: []api.LocationSourceCount{{Source: "edge_geo", VisitCount: 1}},
		},
		Areas: []api.LocationArea{{Country: "CA"}},
	})
	require.Equal(testingT, []api.LocationCountryTotal{
		{Country: "US", Label: "United States", VisitCount: 6, UniqueVisitorCount: 2},
		{Country: "CA", Label: "Canada", VisitCount: 2, UniqueVisitorCount: 1},
	}, partial.CountryTotals)
	require.Len(testingT, partial.Locations, 1)
	require.Equal(testingT, "California", partial.Locations[0].Region)
	require.EqualValues(testingT, 5, partial.Locations[0].VisitCount)
	require.Equal(testingT, []api.LocationSourceCount{{Source: "edge_geo", VisitCount: 2}, {Source: "ip_geo", VisitCount: 3}}, partial.Locations[0].SourceCounts)
}

func TestTrafficIdentityLocationsReview(testingT *testing.T) {
	testingT.Run("bundled_subdivision_names", func(testingT *testing.T) {
		database, err := ipgeo.Open(filepath.Join("..", "..", "configs", "geoip", "dbip-country-region.mmdb"))
		require.NoError(testingT, err)
		visitor := storage.NewID()
		report := readReviewedLocations(testingT, database, "", []model.SiteVisit{
			{VisitorID: visitor, IP: "193.175.54.36"},
			{VisitorID: visitor, IP: "160.45.20.1"},
			{VisitorID: storage.NewID(), IP: "140.147.249.7"},
		})
		require.Len(testingT, report.Locations, 2)
		require.Equal(testingT, "Berlin", report.Locations[0].Region)
		require.EqualValues(testingT, 2, report.Locations[0].VisitCount)
		require.EqualValues(testingT, 1, report.Locations[0].UniqueVisitorCount)
		require.Equal(testingT, "Washington DC", report.Locations[1].Region)
		require.Equal(testingT, "US", report.Locations[1].Country)
	})

	testingT.Run("canonical_country_alias", func(testingT *testing.T) {
		visitor := storage.NewID()
		report := readReviewedLocations(testingT, nil, "", []model.SiteVisit{
			{VisitorID: visitor, GeoSource: "cloudflare", GeoCountry: "UK", GeoRegion: "GB-ENG"},
			{VisitorID: visitor, GeoSource: "cloudflare", GeoCountry: "GB", GeoRegion: "ENG"},
		})
		require.Equal(testingT, []api.LocationCountryTotal{
			{Country: "GB", Label: "United Kingdom", VisitCount: 2, UniqueVisitorCount: 1},
		}, report.CountryTotals)
		require.Len(testingT, report.Locations, 1)
		require.Equal(testingT, "England", report.Locations[0].Region)
	})

	testingT.Run("point_follows_counted_area", func(testingT *testing.T) {
		visitor := storage.NewID()
		report := readReviewedLocations(testingT, geolocationFixture(testingT), "&limit=1", []model.SiteVisit{
			{VisitorID: visitor, GeoSource: "cloudflare", GeoCountry: "US", GeoCity: "Oakland", GeoLatitude: 37.8044, GeoLongitude: -122.2712, IP: "8.8.8.8"},
			{VisitorID: visitor, GeoSource: "cloudflare", GeoCountry: "US"},
			{VisitorID: visitor, GeoSource: "cloudflare", GeoCountry: "US"},
		})
		require.Len(testingT, report.Locations, 1)
		require.Empty(testingT, report.Locations[0].Region, "only the US country-only row makes the limit")
		require.Len(testingT, report.EdgePoints, 1)
		point := report.EdgePoints[0]
		require.Equal(testingT, "Oakland", point.Label)
		require.Empty(testingT, point.Region, "the trusted point did not report a region")
		require.Equal(testingT, []api.LocationArea{{Country: "US", Region: "California"}}, point.Areas)
	})

	testingT.Run("coincident_points", func(testingT *testing.T) {
		visitor := storage.NewID()
		visits := []model.SiteVisit{
			{VisitorID: visitor, GeoSource: "vercel", GeoCountry: "US", GeoCity: "Oakland", GeoLatitude: 37.8044, GeoLongitude: -122.2712, IP: "8.8.8.8"},
			{VisitorID: visitor, GeoSource: "cloudflare", GeoCountry: "US", GeoLatitude: 37.8044, GeoLongitude: -122.2712, IP: "8.8.8.8"},
			{VisitorID: storage.NewID(), GeoSource: "cloudflare", GeoCountry: "US", GeoLatitude: 37.8044, GeoLongitude: -122.2712},
			{GeoSource: "cloudflare", GeoLatitude: 37.8044, GeoLongitude: -122.2712},
		}
		database := geolocationFixture(testingT)
		report := readReviewedLocations(testingT, database, "&limit=1", visits)
		require.Len(testingT, report.EdgePoints, 1)
		point := report.EdgePoints[0]
		require.Equal(testingT, "Oakland", point.Label)
		require.Equal(testingT, "vercel:US:Oakland", point.Signal, "the signal and the label come from the same observation")
		require.EqualValues(testingT, 4, point.VisitCount)
		require.EqualValues(testingT, 2, point.UniqueVisitorCount)
		require.Equal(testingT, []api.LocationSourceCount{{Source: "edge_geo", VisitCount: 4}}, point.SourceCounts)
		require.Equal(testingT, []api.LocationArea{{Country: "US"}, {Country: "US", Region: "California"}}, point.Areas)
		slices.Reverse(visits)
		reversed := readReviewedLocations(testingT, database, "&limit=1", visits)
		require.Equal(testingT, report.EdgePoints, reversed.EdgePoints)
	})

	testingT.Run("country_unresolved", func(testingT *testing.T) {
		visitor := storage.NewID()
		report := readReviewedLocations(testingT, geolocationFixture(testingT), "", []model.SiteVisit{
			{VisitorID: visitor, IP: "9.9.9.9", GeoSource: "cloudflare", GeoLatitude: 43.6532, GeoLongitude: -79.3832},
			{VisitorID: visitor, IP: "9.9.9.9"},
		})
		require.Empty(testingT, report.CountryTotals)
		require.Len(testingT, report.EdgePoints, 1)
		require.Len(testingT, report.Locations, 2)
		signals := map[string]string{}
		for _, row := range report.Locations {
			signals[row.Signal] = row.Label
			require.EqualValues(testingT, 1, row.VisitCount)
		}
		require.Equal(testingT, map[string]string{
			"edge_country_unresolved": "Country unresolved",
			"missing_signal":          "Unknown location",
		}, signals)
		require.Equal(testingT, []api.LocationArea{}, report.EdgePoints[0].Areas)
	})

	testingT.Run("canonical_tie_before_limit", func(testingT *testing.T) {
		visitor := storage.NewID()
		report := readReviewedLocations(testingT, nil, "&sort=unique_visitors&limit=1", []model.SiteVisit{
			{VisitorID: visitor, Locale: "en-US"},
			{VisitorID: visitor, Timezone: "Europe/London"},
		})
		require.Len(testingT, report.Locations, 1)
		require.Equal(testingT, "locale", report.Locations[0].Source)
	})
}

func readReviewedLocations(testingT *testing.T, ipDatabase *ipgeo.Database, query string, visits []model.SiteVisit) api.LocationDistributionResponse {
	testingT.Helper()
	harness := newSiteTestHarness(testingT)
	site := insertSite(testingT, harness.database, "Locations review", testVisitOrigin, testUserEmailAddress)
	now := time.Now().UTC()
	for _, visit := range visits {
		visit.ID, visit.SiteID = storage.NewID(), site.ID
		visit.URL, visit.Path, visit.OccurredAt = testVisitOriginPage, "/page", now
		require.NoError(testingT, harness.database.Create(&visit).Error)
	}
	provider := api.NewDatabaseSiteStatisticsProvider(harness.database).WithIPGeolocation(ipDatabase)
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testVisitOrigin, nil, provider, nil)
	router := gin.New()
	router.Use(func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})
	})
	router.GET("/api/sites/:id/visits/locations", handlers.LocationDistribution)
	server := httptest.NewServer(router)
	testingT.Cleanup(server.Close)
	response, err := server.Client().Get(server.URL + "/api/sites/" + site.ID + "/visits/locations?interval=all" + query)
	require.NoError(testingT, err)
	defer response.Body.Close()
	require.Equal(testingT, http.StatusOK, response.StatusCode)
	var report api.LocationDistributionResponse
	require.NoError(testingT, json.NewDecoder(response.Body).Decode(&report))
	return report
}

func geolocationFixture(testingT *testing.T) *ipgeo.Database {
	testingT.Helper()
	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType: ipgeo.DatabaseType, IPVersion: 6, IncludeReservedNetworks: true,
		Description: map[string]string{"en": "LoopAware integration test geolocation"},
	})
	require.NoError(testingT, err)
	for _, fixture := range []struct{ prefix, code, country, region string }{
		{"8.8.8.0/24", "US", "United States", "California"},
		{"9.9.9.0/24", "ZZ", "Undefined", ""},
		{"2606:4700::/32", "CA", "Canada", ""},
		{"100.64.0.0/10", "US", "United States", "California"},
	} {
		_, network, err := net.ParseCIDR(fixture.prefix)
		require.NoError(testingT, err)
		fields := mmdbtype.Map{"country": mmdbtype.Map{
			"iso_code": mmdbtype.String(fixture.code), "names": mmdbtype.Map{"en": mmdbtype.String(fixture.country)},
		}}
		if fixture.region != "" {
			fields["subdivisions"] = mmdbtype.Slice{mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String(fixture.region)}}}
		}
		require.NoError(testingT, writer.Insert(network, fields))
	}
	file, err := os.Create(filepath.Join(testingT.TempDir(), "test.mmdb"))
	require.NoError(testingT, err)
	_, err = writer.WriteTo(file)
	require.NoError(testingT, err)
	require.NoError(testingT, file.Close())
	database, err := ipgeo.Open(file.Name())
	require.NoError(testingT, err)
	return database
}
