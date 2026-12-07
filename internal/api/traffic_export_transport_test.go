package api_test

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/MarkoPoloResearchLab/loopaware/internal/api"
	"github.com/MarkoPoloResearchLab/loopaware/internal/model"
	"github.com/MarkoPoloResearchLab/loopaware/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type exportLocationResolver struct {
	api.SiteStatisticsProvider
	resolve func(model.SiteVisit) (api.LocationDistributionStat, error)
}

func (resolver exportLocationResolver) ResolveVisitLocation(visit model.SiteVisit) (api.LocationDistributionStat, error) {
	return resolver.resolve(visit)
}

func detailedTrafficExportServer(testingT *testing.T, harness siteTestHarness, siteID string, resolver exportLocationResolver, logger *zap.Logger) (*httptest.Server, string) {
	testingT.Helper()
	handlers := api.NewSiteHandlers(harness.database, logger, testVisitOrigin, nil, resolver, nil)
	router := gin.New()
	router.Use(api.RequestRecovery(logger), func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})
	})
	router.GET("/api/sites/:id/visits/export", handlers.ExportTraffic)
	server := httptest.NewServer(router)
	testingT.Cleanup(server.Close)
	return server, server.URL + "/api/sites/" + siteID + "/visits/export?interval=all"
}

func TestTrafficIdentityExportStreamsOrderedVisits(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := insertSite(testingT, harness.database, "Paged export", testVisitOrigin, testUserEmailAddress)
	occurred := time.Now().UTC()
	const visitCount = 600
	visits := make([]model.SiteVisit, visitCount)
	for index := range visits {
		visits[index] = model.SiteVisit{
			ID:     fmt.Sprintf("00000000-0000-0000-0000-%012d", index),
			SiteID: site.ID, VisitorID: storage.NewID(), URL: testVisitOriginPage, Path: "/page",
			OccurredAt: occurred,
		}
	}
	visits[0].OccurredAt = occurred.Add(-time.Hour)
	require.NoError(testingT, harness.database.CreateInBatches(&visits, 100).Error)

	nextLookup := make(chan struct{})
	continueLookup := make(chan struct{})
	releaseLookup := sync.OnceFunc(func() { close(continueLookup) })
	defer releaseLookup()
	provider := api.NewDatabaseSiteStatisticsProvider(harness.database)
	resolver := exportLocationResolver{SiteStatisticsProvider: provider, resolve: func(visit model.SiteVisit) (api.LocationDistributionStat, error) {
		if visit.ID == visits[visitCount-2].ID {
			close(nextLookup)
			<-continueLookup
		}
		return provider.ResolveVisitLocation(visit)
	}}
	server, exportURL := detailedTrafficExportServer(testingT, harness, site.ID, resolver, zap.NewNop())
	requestContext, cancel := context.WithTimeout(testingT.Context(), 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(requestContext, http.MethodGet, exportURL, nil)
	require.NoError(testingT, err)
	response, err := server.Client().Do(request)
	require.NoError(testingT, err, "the download should start while a later lookup waits")
	defer response.Body.Close()
	require.Equal(testingT, http.StatusOK, response.StatusCode)
	csvReader := csv.NewReader(response.Body)
	header, err := csvReader.Read()
	require.NoError(testingT, err)
	require.Equal(testingT, "visitor_id", header[4])
	newest, err := csvReader.Read()
	require.NoError(testingT, err)
	require.Equal(testingT, visits[visitCount-1].VisitorID, newest[4])

	select {
	case <-nextLookup:
	case <-requestContext.Done():
		testingT.Fatal("export did not reach the paused lookup")
	}
	require.NoError(testingT, harness.database.WithContext(requestContext).Create(&model.SiteVisit{
		ID: storage.NewID(), SiteID: site.ID, OccurredAt: occurred.Add(time.Second),
	}).Error, "the export must release the database before writing the page")

	releaseLookup()
	remaining, err := csvReader.ReadAll()
	require.NoError(testingT, err)
	require.Len(testingT, remaining, visitCount-1)
	for index, row := range remaining {
		require.Equal(testingT, visits[visitCount-2-index].VisitorID, row[4])
	}
}

func TestTrafficIdentityExportSignalsLookupFailure(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := insertSite(testingT, harness.database, "Export lookup failure", testVisitOrigin, testUserEmailAddress)
	occurred := time.Now().UTC()
	older := model.SiteVisit{ID: storage.NewID(), SiteID: site.ID, URL: testVisitOriginPage, OccurredAt: occurred.Add(-time.Minute)}
	newest := model.SiteVisit{ID: storage.NewID(), SiteID: site.ID, URL: testVisitOriginPage, VisitorID: storage.NewID(), OccurredAt: occurred}
	require.NoError(testingT, harness.database.Create(&[]model.SiteVisit{older, newest}).Error)
	const privateLookupDetail = "private visit lookup detail"

	for _, scenario := range []struct{ name, failureID string }{
		{name: "before streaming", failureID: newest.ID},
		{name: "during streaming", failureID: older.ID},
	} {
		testingT.Run(scenario.name, func(testingT *testing.T) {
			provider := api.NewDatabaseSiteStatisticsProvider(harness.database)
			resolver := exportLocationResolver{SiteStatisticsProvider: provider, resolve: func(visit model.SiteVisit) (api.LocationDistributionStat, error) {
				if visit.ID == scenario.failureID {
					return api.LocationDistributionStat{}, errors.New(privateLookupDetail)
				}
				return provider.ResolveVisitLocation(visit)
			}}
			core, logs := observer.New(zap.ErrorLevel)
			testingT.Cleanup(func() {
				entries := logs.FilterMessage("traffic_export_failed").All()
				require.Len(testingT, entries, 1)
				require.NotContains(testingT, fmt.Sprint(entries[0].ContextMap()), privateLookupDetail)
				require.Equal(testingT, scenario.failureID != newest.ID, entries[0].ContextMap()["response_started"])
			})
			server, exportURL := detailedTrafficExportServer(testingT, harness, site.ID, resolver, zap.New(core))
			response, err := server.Client().Get(exportURL)
			require.NoError(testingT, err)
			defer response.Body.Close()
			if scenario.failureID == newest.ID {
				require.Equal(testingT, http.StatusInternalServerError, response.StatusCode)
				require.Empty(testingT, response.Header.Get("Content-Disposition"))
				body, err := io.ReadAll(response.Body)
				require.NoError(testingT, err)
				require.JSONEq(testingT, `{"error":"query_failed"}`, string(body))
				return
			}

			require.Equal(testingT, http.StatusOK, response.StatusCode)
			reader := csv.NewReader(response.Body)
			header, err := reader.Read()
			require.NoError(testingT, err)
			require.Equal(testingT, "visitor_id", header[4])
			row, err := reader.Read()
			require.NoError(testingT, err)
			require.Equal(testingT, newest.VisitorID, row[4])
			_, err = reader.Read()
			require.ErrorIs(testingT, err, io.ErrUnexpectedEOF)
		})
	}
}
