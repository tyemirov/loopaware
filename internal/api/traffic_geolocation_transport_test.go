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
	require.Len(testingT, all.Locations, 5)
	require.Equal(testingT, api.LocationPoint{
		Label: "California, United States", Source: "ip_geo", Signal: ipgeo.AttributionURL, Country: "US", Region: "California", VisitCount: 4, UniqueVisitorCount: 1,
	}, all.Locations[0])
	require.Contains(testingT, all.Locations, api.LocationPoint{
		Label: "Canada", Source: "ip_geo", Signal: ipgeo.AttributionURL, Country: "CA", VisitCount: 1, UniqueVisitorCount: 1,
	})
	var recent api.LocationDistributionResponse
	require.NoError(testingT, json.NewDecoder(getReport("locations?interval=7days").Body).Decode(&recent))
	require.Len(testingT, recent.Locations, 5)
	require.Equal(testingT, int64(2), recent.Locations[0].VisitCount)
	for _, location := range recent.Locations[1:] {
		require.Equal(testingT, int64(1), location.VisitCount)
	}
	var edgeLocations []string
	for _, location := range recent.Locations {
		if location.Source == "edge_geo" {
			require.Equal(testingT, "GB", location.Country)
			edgeLocations = append(edgeLocations, location.City)
		}
	}
	require.ElementsMatch(testingT, []string{"London", ""}, edgeLocations, "Detailed and conflicting edge evidence keeps precedence")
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
