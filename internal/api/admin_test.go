package api_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/MarkoPoloResearchLab/loopaware/internal/api"
	"github.com/MarkoPoloResearchLab/loopaware/internal/model"
	"github.com/MarkoPoloResearchLab/loopaware/internal/storage"
	"github.com/MarkoPoloResearchLab/loopaware/internal/testutil"
	"github.com/MarkoPoloResearchLab/loopaware/pkg/favicon"
)

const (
	testAdminEmailAddress               = "admin@example.com"
	testUserEmailAddress                = "user@example.com"
	testCreatorEmail                    = "creator@example.com"
	testAlternateOwnerEmailAddress      = "owner@example.com"
	testSessionContextKey               = "api_current_user"
	testWidgetBaseURL                   = "https://gravity.mprlab.com/"
	jsonErrorKey                        = "error"
	errorCodeSiteExists                 = "site_exists"
	errorCodeInvalidWidgetSide          = "invalid_widget_side"
	errorCodeInvalidWidgetOffset        = "invalid_widget_offset"
	errorCodeInvalidWidgetVisibility    = "invalid_widget_feedback_visibility"
	defaultWidgetTestBubbleSide         = "right"
	defaultWidgetTestBottomOffsetPixels = 16
	customWidgetTestBubbleSide          = "left"
	customWidgetTestBottomOffsetPixels  = 48
	testInvalidSubscriberStatus         = "pending"
	testMissingSubscriberID             = "missing-subscriber"
	testStatsErrorMessage               = "stats provider error"
)

type siteTestHarness struct {
	handlers *api.SiteHandlers
	database *gorm.DB
}

type failingStatsProvider struct {
	visitCountError           error
	uniqueVisitorCountError   error
	topPagesError             error
	visitTrendError           error
	visitAttributionError     error
	visitEngagementError      error
	deviceBreakdownError      error
	locationDistributionError error
}

func (provider *failingStatsProvider) FeedbackCount(context.Context, string) (int64, error) {
	return 0, nil
}

func (provider *failingStatsProvider) SubscriberCount(context.Context, string) (int64, error) {
	return 0, nil
}

func (provider *failingStatsProvider) VisitCount(context.Context, string) (int64, error) {
	return 0, provider.visitCountError
}

func (provider *failingStatsProvider) VisitCountForDays(context.Context, string, int) (int64, error) {
	return 0, provider.visitCountError
}

func (provider *failingStatsProvider) UniqueVisitorCount(context.Context, string) (int64, error) {
	return 0, provider.uniqueVisitorCountError
}

func (provider *failingStatsProvider) UniqueVisitorCountForDays(context.Context, string, int) (int64, error) {
	return 0, provider.uniqueVisitorCountError
}

func (provider *failingStatsProvider) TopPages(context.Context, string, int, api.TrafficSort) ([]api.TopPageStat, error) {
	return nil, provider.topPagesError
}

func (provider *failingStatsProvider) TopPagesForDays(context.Context, string, int, int, api.TrafficSort) ([]api.TopPageStat, error) {
	return nil, provider.topPagesError
}

func (provider *failingStatsProvider) VisitTrend(context.Context, string, int) ([]api.DailyVisitTrendStat, error) {
	return nil, provider.visitTrendError
}

func (provider *failingStatsProvider) VisitTrendAll(context.Context, string) ([]api.DailyVisitTrendStat, error) {
	return nil, provider.visitTrendError
}

func (provider *failingStatsProvider) VisitAttribution(context.Context, string, int, api.TrafficSort) (api.VisitAttributionBreakdown, error) {
	return api.VisitAttributionBreakdown{}, provider.visitAttributionError
}

func (provider *failingStatsProvider) VisitAttributionForDays(context.Context, string, int, int, api.TrafficSort) (api.VisitAttributionBreakdown, error) {
	return api.VisitAttributionBreakdown{}, provider.visitAttributionError
}

func (provider *failingStatsProvider) VisitEngagement(context.Context, string, int) (api.VisitEngagementStat, error) {
	return api.VisitEngagementStat{}, provider.visitEngagementError
}

func (provider *failingStatsProvider) VisitEngagementAll(context.Context, string) (api.VisitEngagementStat, error) {
	return api.VisitEngagementStat{}, provider.visitEngagementError
}

func (provider *failingStatsProvider) DeviceBreakdown(context.Context, string, int, api.TrafficSort) (api.DeviceBreakdownStat, error) {
	return api.DeviceBreakdownStat{}, provider.deviceBreakdownError
}

func (provider *failingStatsProvider) DeviceBreakdownForDays(context.Context, string, int, int, api.TrafficSort) (api.DeviceBreakdownStat, error) {
	return api.DeviceBreakdownStat{}, provider.deviceBreakdownError
}

func (provider *failingStatsProvider) LocationDistribution(context.Context, string, int, api.TrafficSort) (api.LocationReport, error) {
	return api.LocationReport{}, provider.locationDistributionError
}

func (provider *failingStatsProvider) LocationDistributionForDays(context.Context, string, int, int, api.TrafficSort) (api.LocationReport, error) {
	return api.LocationReport{}, provider.locationDistributionError
}

func (provider *failingStatsProvider) ResolveVisitLocation(model.SiteVisit) (api.LocationDistributionStat, error) {
	return api.LocationDistributionStat{}, provider.locationDistributionError
}

func newSiteTestHarness(testingT *testing.T) siteTestHarness {
	testingT.Helper()

	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, openErr := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, openErr)
	database = testutil.ConfigureDatabaseLogger(testingT, database)
	require.NoError(testingT, storage.AutoMigrate(database))

	handlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, nil)

	return siteTestHarness{handlers: handlers, database: database}
}

func TestCurrentUserReturnsAvatarPayload(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/me", nil)
	expectedAvatarURL := "/api/me/avatar?v=123"
	context.Set(testSessionContextKey, &api.CurrentUser{
		Email:      testUserEmailAddress,
		Name:       "Display Name",
		Role:       api.RoleUser,
		PictureURL: expectedAvatarURL,
	})

	harness.handlers.CurrentUser(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var payload struct {
		Email  string `json:"email"`
		Name   string `json:"name"`
		Role   string `json:"role"`
		Avatar struct {
			URL string `json:"url"`
		} `json:"avatar"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &payload))
	require.Equal(testingT, testUserEmailAddress, payload.Email)
	require.Equal(testingT, "Display Name", payload.Name)
	require.Equal(testingT, string(api.RoleUser), payload.Role)
	require.Equal(testingT, expectedAvatarURL, payload.Avatar.URL)
}

func TestCurrentUserRequiresAuth(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/me", nil)
	harness.handlers.CurrentUser(context)
	require.Equal(testingT, http.StatusUnauthorized, recorder.Code)
}

func TestListMessagesBySiteRequiresSiteID(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites//messages", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.ListMessagesBySite(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
}

func TestListMessagesBySiteRequiresAuth(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/site-id/messages", nil)
	context.Params = gin.Params{{Key: "id", Value: "site-id"}}

	harness.handlers.ListMessagesBySite(context)
	require.Equal(testingT, http.StatusUnauthorized, recorder.Code)
}

func TestListMessagesBySiteRejectsForbidden(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Forbidden Messages Site",
		AllowedOrigin: "http://forbidden-messages.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/messages", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.ListMessagesBySite(context)
	require.Equal(testingT, http.StatusForbidden, recorder.Code)
}

func TestListMessagesBySiteReturnsOrderedUnixTimestamps(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "List Messages Site",
		AllowedOrigin: "http://list.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	firstFeedback := model.Feedback{
		ID:        storage.NewID(),
		SiteID:    site.ID,
		Contact:   "first@example.com",
		Message:   "First",
		CreatedAt: time.Now().Add(-time.Minute),
	}
	secondFeedback := model.Feedback{
		ID:        storage.NewID(),
		SiteID:    site.ID,
		Contact:   "second@example.com",
		Message:   "Second",
		CreatedAt: time.Now(),
	}
	require.NoError(testingT, harness.database.Create(&firstFeedback).Error)
	require.NoError(testingT, harness.database.Create(&secondFeedback).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/messages", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.ListMessagesBySite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody struct {
		SiteID   string `json:"site_id"`
		Messages []struct {
			Identifier string `json:"id"`
			CreatedAt  int64  `json:"created_at"`
		} `json:"messages"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, site.ID, responseBody.SiteID)
	require.Len(testingT, responseBody.Messages, 2)
	require.GreaterOrEqual(testingT, responseBody.Messages[0].CreatedAt, responseBody.Messages[1].CreatedAt)
}

func TestListMessagesBySiteIncludesDelivery(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Delivery Site",
		AllowedOrigin: "http://delivery.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	feedback := model.Feedback{
		ID:        storage.NewID(),
		SiteID:    site.ID,
		Contact:   "submitter@example.com",
		Message:   "Delivery expectations",
		Delivery:  model.FeedbackDeliveryTexted,
		CreatedAt: time.Now(),
	}
	require.NoError(testingT, harness.database.Create(&feedback).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/messages", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.ListMessagesBySite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody struct {
		Messages []struct {
			Delivery string `json:"delivery"`
		} `json:"messages"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Len(testingT, responseBody.Messages, 1)
	require.Equal(testingT, model.FeedbackDeliveryTexted, responseBody.Messages[0].Delivery)
}

func TestListMessagesBySiteIncludesSentiment(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Sentiment Site",
		AllowedOrigin: "http://sentiment.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	feedback := model.Feedback{
		ID:        storage.NewID(),
		SiteID:    site.ID,
		Contact:   "submitter@example.com",
		Message:   "",
		Sentiment: model.FeedbackSentimentHappy,
		CreatedAt: time.Now(),
	}
	require.NoError(testingT, harness.database.Create(&feedback).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/messages", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.ListMessagesBySite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody struct {
		Messages []struct {
			Sentiment string `json:"sentiment"`
		} `json:"messages"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Len(testingT, responseBody.Messages, 1)
	require.Equal(testingT, model.FeedbackSentimentHappy, responseBody.Messages[0].Sentiment)
}

func TestListSitesUsesPublicBaseURLForWidget(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:                         storage.NewID(),
		Name:                       "Widget Site",
		AllowedOrigin:              "https://client.example",
		OwnerEmail:                 testAdminEmailAddress,
		WidgetBubbleSide:           defaultWidgetTestBubbleSide,
		WidgetBubbleBottomOffsetPx: defaultWidgetTestBottomOffsetPixels,
		FaviconData:                []byte{0x01, 0x02, 0x03},
		FaviconContentType:         "image/png",
		FaviconOrigin:              "https://client.example",
		FaviconFetchedAt:           time.Now(),
	}
	require.NoError(testingT, harness.database.Create(&site).Error)
	for index := 0; index < 5; index++ {
		feedback := model.Feedback{
			ID:      storage.NewID(),
			SiteID:  site.ID,
			Contact: fmt.Sprintf("contact-%d@example.com", index),
			Message: fmt.Sprintf("Message %d", index),
		}
		require.NoError(testingT, harness.database.Create(&feedback).Error)
	}
	subscriber := model.Subscriber{
		ID:     storage.NewID(),
		SiteID: site.ID,
		Email:  "reader@example.com",
		Status: model.SubscriberStatusConfirmed,
	}
	require.NoError(testingT, harness.database.Create(&subscriber).Error)
	visitorID := storage.NewID()
	visits := []model.SiteVisitInput{
		{SiteID: site.ID, URL: "https://client.example/pricing", VisitorID: visitorID},
		{SiteID: site.ID, URL: "https://client.example/docs", VisitorID: visitorID},
		{SiteID: site.ID, URL: "https://client.example/bot", VisitorID: storage.NewID(), IsBot: true},
	}
	for _, input := range visits {
		visit, visitErr := model.NewSiteVisit(input)
		require.NoError(testingT, visitErr)
		require.NoError(testingT, harness.database.Create(&visit).Error)
	}
	recorder, context := newJSONContext(http.MethodGet, strings.TrimRight(testWidgetBaseURL, "/")+"/api/sites", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.ListSites(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody struct {
		Sites []struct {
			Identifier               string `json:"id"`
			Widget                   string `json:"widget"`
			FaviconURL               string `json:"favicon_url"`
			FeedbackCount            int64  `json:"feedback_count"`
			SubscriberCount          int64  `json:"subscriber_count"`
			VisitCount               int64  `json:"visit_count"`
			UniqueVisitorCount       int64  `json:"unique_visitor_count"`
			WidgetBubbleSide         string `json:"widget_bubble_side"`
			WidgetBubbleBottomOffset int    `json:"widget_bubble_bottom_offset"`
		} `json:"sites"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Len(testingT, responseBody.Sites, 1)

	expectedBaseURL := strings.TrimRight(testWidgetBaseURL, "/")
	expectedWidget := fmt.Sprintf("<script defer src=\"%s/widget.js?site_id=%s\"></script>", expectedBaseURL, site.ID)
	require.Equal(testingT, expectedWidget, responseBody.Sites[0].Widget)
	expectedFavicon := fmt.Sprintf("/api/sites/%s/favicon?ts=%d", site.ID, site.FaviconFetchedAt.UTC().Unix())
	require.Equal(testingT, expectedFavicon, responseBody.Sites[0].FaviconURL)
	require.Equal(testingT, int64(5), responseBody.Sites[0].FeedbackCount)
	require.Equal(testingT, int64(1), responseBody.Sites[0].SubscriberCount)
	require.Equal(testingT, int64(2), responseBody.Sites[0].VisitCount)
	require.Equal(testingT, int64(1), responseBody.Sites[0].UniqueVisitorCount)
	require.Equal(testingT, defaultWidgetTestBubbleSide, responseBody.Sites[0].WidgetBubbleSide)
	require.Equal(testingT, defaultWidgetTestBottomOffsetPixels, responseBody.Sites[0].WidgetBubbleBottomOffset)
}

func TestListSitesUsesSplitOriginAPIParamForWidget(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:                         storage.NewID(),
		Name:                       "Split Origin Widget Site",
		AllowedOrigin:              "https://client.example",
		OwnerEmail:                 testAdminEmailAddress,
		WidgetBubbleSide:           defaultWidgetTestBubbleSide,
		WidgetBubbleBottomOffsetPx: defaultWidgetTestBottomOffsetPixels,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	apiOrigin := "https://loopaware-api.mprlab.com"
	recorder, context := newJSONContext(http.MethodGet, apiOrigin+"/api/sites", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.ListSites(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody struct {
		Sites []struct {
			Widget string `json:"widget"`
		} `json:"sites"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Len(testingT, responseBody.Sites, 1)

	expectedBaseURL := strings.TrimRight(testWidgetBaseURL, "/")
	expectedWidget := fmt.Sprintf(
		"<script defer src=\"%s/widget.js?site_id=%s&api_origin=%s\"></script>",
		expectedBaseURL,
		site.ID,
		url.QueryEscape(apiOrigin),
	)
	require.Equal(testingT, expectedWidget, responseBody.Sites[0].Widget)
}

func TestListSitesReturnsOwnerSitesForNonAdminRegardlessOfEmailCase(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	ownerEmail := "Owner.MixedCase@Example.com"
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Owner Filter Site",
		AllowedOrigin: "https://filters.example",
		OwnerEmail:    ownerEmail,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: strings.ToLower(ownerEmail), Role: api.RoleUser})

	harness.handlers.ListSites(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody struct {
		Sites []struct {
			Identifier string `json:"id"`
		} `json:"sites"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Len(testingT, responseBody.Sites, 1)
	require.Equal(testingT, site.ID, responseBody.Sites[0].Identifier)
}

func TestListSitesReturnsCreatorSitesForNonAdmin(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Creator Visibility Site",
		AllowedOrigin: "https://creator-visibility.example",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testCreatorEmail,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testCreatorEmail, Role: api.RoleUser})

	harness.handlers.ListSites(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody struct {
		Sites []struct {
			Identifier string `json:"id"`
		} `json:"sites"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Len(testingT, responseBody.Sites, 1)
	require.Equal(testingT, site.ID, responseBody.Sites[0].Identifier)
}

func TestListSitesIncludesAllSitesForAdmin(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	adminSite := model.Site{
		ID:            storage.NewID(),
		Name:          "Admin Visibility Anchor",
		AllowedOrigin: "https://admin-visibility.example",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&adminSite).Error)

	userManagedSite := model.Site{
		ID:            storage.NewID(),
		Name:          "Admin Should See",
		AllowedOrigin: "https://admin-sees-user.example",
		OwnerEmail:    testAlternateOwnerEmailAddress,
		CreatorEmail:  testUserEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&userManagedSite).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.ListSites(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody struct {
		Sites []struct {
			Identifier string `json:"id"`
		} `json:"sites"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))

	returnedSites := make(map[string]struct{}, len(responseBody.Sites))
	for _, site := range responseBody.Sites {
		returnedSites[site.Identifier] = struct{}{}
	}
	_, adminSiteFound := returnedSites[adminSite.ID]
	_, userManagedSiteFound := returnedSites[userManagedSite.ID]
	require.True(testingT, adminSiteFound)
	require.True(testingT, userManagedSiteFound)
}

func TestListSitesExcludesForeignSitesForNonAdmin(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	managedSite := model.Site{
		ID:            storage.NewID(),
		Name:          "User Managed Site",
		AllowedOrigin: "https://user-managed.example",
		OwnerEmail:    testAlternateOwnerEmailAddress,
		CreatorEmail:  testUserEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&managedSite).Error)

	foreignSite := model.Site{
		ID:            storage.NewID(),
		Name:          "Foreign Visibility Site",
		AllowedOrigin: "https://foreign-visibility.example",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&foreignSite).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.ListSites(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody struct {
		Sites []struct {
			Identifier string `json:"id"`
		} `json:"sites"`
	}
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))

	require.Len(testingT, responseBody.Sites, 1)
	require.Equal(testingT, managedSite.ID, responseBody.Sites[0].Identifier)
}

func TestSiteFaviconRequiresSiteID(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites//favicon", nil)
	harness.handlers.SiteFavicon(context)

	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
}

func TestSiteFaviconRequiresAuth(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/unknown/favicon", nil)
	context.Params = gin.Params{{Key: "id", Value: "unknown"}}

	harness.handlers.SiteFavicon(context)
	require.Equal(testingT, http.StatusUnauthorized, recorder.Code)
}

func TestSiteFaviconRejectsForbidden(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Forbidden Site",
		AllowedOrigin: "https://forbidden.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/favicon", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.SiteFavicon(context)
	require.Equal(testingT, http.StatusForbidden, recorder.Code)
}

func TestSiteFaviconReturnsNotFoundWhenMissingData(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Empty Icon Site",
		AllowedOrigin: "https://empty-icon.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/favicon", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.SiteFavicon(context)
	require.Equal(testingT, http.StatusNotFound, recorder.Code)
}

func TestSiteFaviconDefaultsContentType(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Default Icon Site",
		AllowedOrigin: "https://default-icon.example",
		OwnerEmail:    testAdminEmailAddress,
		FaviconData:   []byte{0x01, 0x02},
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/favicon", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.SiteFavicon(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	require.Equal(testingT, "application/octet-stream", recorder.Header().Get("Content-Type"))
	require.Equal(testingT, site.FaviconData, recorder.Body.Bytes())
}

func TestSiteFaviconReturnsStoredIcon(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:                 storage.NewID(),
		Name:               "Icon Site",
		AllowedOrigin:      "https://icon.example",
		OwnerEmail:         testAdminEmailAddress,
		FaviconData:        []byte{0x10, 0x20, 0x30},
		FaviconContentType: "image/png",
		FaviconOrigin:      "https://icon.example",
		FaviconFetchedAt:   time.Now(),
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/favicon", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.SiteFavicon(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	require.Equal(testingT, "image/png", recorder.Header().Get("Content-Type"))
	require.Equal(testingT, []byte{0x10, 0x20, 0x30}, recorder.Body.Bytes())
}

func TestStreamFaviconUpdatesRequiresAuth(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/favicons/events", nil)
	harness.handlers.StreamFaviconUpdates(context)

	require.Equal(testingT, http.StatusUnauthorized, recorder.Code)
}

func TestStreamFaviconUpdatesRequiresManager(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/favicons/events", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.StreamFaviconUpdates(context)
	require.Equal(testingT, http.StatusServiceUnavailable, recorder.Code)
}

func TestStreamFeedbackUpdatesRequiresAuth(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/feedback/events", nil)
	harness.handlers.StreamFeedbackUpdates(context)

	require.Equal(testingT, http.StatusUnauthorized, recorder.Code)
}

func TestStreamFeedbackUpdatesRequiresBroadcaster(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/feedback/events", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.StreamFeedbackUpdates(context)
	require.Equal(testingT, http.StatusServiceUnavailable, recorder.Code)
}

type streamStubFaviconResolver struct {
	asset *favicon.Asset
	mu    sync.Mutex
	calls int
}

func (resolver *streamStubFaviconResolver) Resolve(_ context.Context, _ string) (string, error) {
	return "", nil
}

func (resolver *streamStubFaviconResolver) ResolveAsset(_ context.Context, _ string) (*favicon.Asset, error) {
	resolver.mu.Lock()
	resolver.calls++
	resolver.mu.Unlock()
	return resolver.asset, nil
}

func (resolver *streamStubFaviconResolver) callCount() int {
	resolver.mu.Lock()
	defer resolver.mu.Unlock()
	return resolver.calls
}

func TestStreamFaviconUpdatesEmitsEvents(testingT *testing.T) {
	testingT.Helper()

	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, openErr := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, openErr)
	database = testutil.ConfigureDatabaseLogger(testingT, database)
	require.NoError(testingT, storage.AutoMigrate(database))

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Streamed Site",
		AllowedOrigin: "https://stream.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, database.Create(&site).Error)

	resolver := &streamStubFaviconResolver{asset: &favicon.Asset{ContentType: "image/png", Data: []byte{0x05}}}
	service := favicon.NewService(resolver)
	faviconManager := api.NewSiteFaviconManager(
		database,
		service,
		zap.NewNop(),
		api.WithFaviconIntervals(5*time.Millisecond, 5*time.Millisecond),
	)
	faviconManager.Start(context.Background())
	testingT.Cleanup(faviconManager.Stop)

	handlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, faviconManager, nil, nil)

	engine := gin.New()
	engine.GET("/stream", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		handlers.StreamFaviconUpdates(context)
	})

	server := newHTTPTestServer(testingT, engine)

	client := server.Client()
	request, err := http.NewRequest(http.MethodGet, server.URL+"/stream", nil)
	require.NoError(testingT, err)
	response, err := client.Do(request)
	require.NoError(testingT, err)
	testingT.Cleanup(func() {
		_ = response.Body.Close()
	})
	require.Equal(testingT, "text/event-stream", response.Header.Get("Content-Type"))

	events := make(chan struct {
		name string
		data string
	}, 1)
	go func() {
		reader := bufio.NewReader(response.Body)
		var eventName string
		var dataPayload string
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				close(events)
				return
			}
			line = strings.TrimRight(line, "\r\n")
			if strings.HasPrefix(line, "event: ") {
				eventName = strings.TrimPrefix(line, "event: ")
				continue
			}
			if strings.HasPrefix(line, "data: ") {
				dataPayload = strings.TrimPrefix(line, "data: ")
				continue
			}
			if line == "" && eventName != "" && dataPayload != "" {
				events <- struct {
					name string
					data string
				}{name: eventName, data: dataPayload}
				return
			}
		}
	}()

	faviconManager.ScheduleFetch(site)

	require.Eventually(testingT, func() bool {
		return resolver.callCount() > 0
	}, 2*time.Second, 10*time.Millisecond)

	select {
	case payload, ok := <-events:
		require.True(testingT, ok)
		require.Equal(testingT, "favicon_updated", payload.name)
		require.Contains(testingT, payload.data, site.ID)
		require.Contains(testingT, payload.data, "favicon_url")
	case <-time.After(5 * time.Second):
		testingT.Fatal("timed out waiting for SSE event")
	}
}

func TestStreamFeedbackUpdatesReceivesCreateEvents(testingT *testing.T) {
	testingT.Helper()

	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, openErr := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, openErr)
	database = testutil.ConfigureDatabaseLogger(testingT, database)
	require.NoError(testingT, storage.AutoMigrate(database))

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Feedback Stream Site",
		AllowedOrigin: "",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testAdminEmailAddress,
	}
	require.NoError(testingT, database.Create(&site).Error)

	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	testingT.Cleanup(feedbackBroadcaster.Close)
	subscriptionEvents := api.NewSubscriptionTestEventBroadcaster()
	testingT.Cleanup(subscriptionEvents.Close)
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	publicHandlers := api.NewPublicHandlers(database, zap.NewNop(), feedbackBroadcaster, subscriptionEvents, nil, nil, true, testWidgetBaseURL, "unit-test-session-secret", nil, api.VisitCollectionPolicy{})

	engine := gin.New()
	engine.GET("/stream", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.StreamFeedbackUpdates(context)
	})
	engine.POST("/public/feedback", func(context *gin.Context) {
		publicHandlers.CreateFeedback(context)
	})

	server := newHTTPTestServer(testingT, engine)

	client := server.Client()

	request, err := http.NewRequest(http.MethodGet, server.URL+"/stream", nil)
	require.NoError(testingT, err)

	response, err := client.Do(request)
	require.NoError(testingT, err)
	testingT.Cleanup(func() {
		_ = response.Body.Close()
	})
	require.Equal(testingT, "text/event-stream", response.Header.Get("Content-Type"))

	type eventPayload struct {
		name string
		data string
	}
	events := make(chan eventPayload, 1)
	go func() {
		reader := bufio.NewReader(response.Body)
		var eventName string
		var dataPayload string
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				close(events)
				return
			}
			line = strings.TrimRight(line, "\r\n")
			if strings.HasPrefix(line, "event: ") {
				eventName = strings.TrimPrefix(line, "event: ")
				continue
			}
			if strings.HasPrefix(line, "data: ") {
				dataPayload = strings.TrimPrefix(line, "data: ")
				continue
			}
			if line == "" && eventName != "" && dataPayload != "" {
				events <- eventPayload{name: eventName, data: dataPayload}
				return
			}
		}
	}()

	feedbackRequestBody := bytes.NewBufferString(fmt.Sprintf(`{"site_id":"%s","contact":"person@example.com","message":"Hello"}`, site.ID))
	createRequest, err := http.NewRequest(http.MethodPost, server.URL+"/public/feedback", feedbackRequestBody)
	require.NoError(testingT, err)
	createRequest.Header.Set("Content-Type", "application/json")
	createResponse, err := client.Do(createRequest)
	require.NoError(testingT, err)
	require.Equal(testingT, http.StatusOK, createResponse.StatusCode)
	testingT.Cleanup(func() {
		_ = createResponse.Body.Close()
	})

	select {
	case payload, ok := <-events:
		require.True(testingT, ok)
		require.Equal(testingT, "feedback_created", payload.name)
		var decoded map[string]any
		require.NoError(testingT, json.Unmarshal([]byte(payload.data), &decoded))
		require.Equal(testingT, site.ID, decoded["site_id"])
		require.Greater(testingT, decoded["created_at"], float64(0))
		require.Equal(testingT, float64(1), decoded["feedback_count"])
	case <-time.After(5 * time.Second):
		testingT.Fatal("timed out waiting for feedback SSE event")
	}
}

func TestNonAdminCannotAccessForeignSite(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Foreign Site",
		AllowedOrigin: "http://foreign.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/messages", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.ListMessagesBySite(context)
	require.Equal(testingT, http.StatusForbidden, recorder.Code)
}

func TestCreateSiteAllowsAdminToSpecifyOwner(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	payload := map[string]string{
		"name":           "Admin Created",
		"allowed_origin": "http://owned.example",
		"owner_email":    testUserEmailAddress,
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, "Admin Created", responseBody["name"])
	require.Equal(testingT, "http://owned.example", responseBody["allowed_origin"])
	require.Equal(testingT, testUserEmailAddress, responseBody["owner_email"])
	require.Equal(testingT, float64(0), responseBody["feedback_count"])
	require.Equal(testingT, defaultWidgetTestBubbleSide, responseBody["widget_bubble_side"])
	require.Equal(testingT, float64(defaultWidgetTestBottomOffsetPixels), responseBody["widget_bubble_bottom_offset"])

	var createdSite model.Site
	require.NoError(testingT, harness.database.First(&createdSite, "name = ?", "Admin Created").Error)
	require.Equal(testingT, testUserEmailAddress, createdSite.OwnerEmail)
	require.Equal(testingT, testAdminEmailAddress, createdSite.CreatorEmail)
	require.Equal(testingT, defaultWidgetTestBubbleSide, createdSite.WidgetBubbleSide)
	require.Equal(testingT, defaultWidgetTestBottomOffsetPixels, createdSite.WidgetBubbleBottomOffsetPx)
}

func TestCreateSitePersistsWidgetAndTrafficAllowedOrigins(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	payload := map[string]string{
		"name":                    "Widget Origins",
		"allowed_origin":          "http://origin.example",
		"owner_email":             testUserEmailAddress,
		"widget_allowed_origins":  "http://widget.example, http://secondary.example",
		"traffic_allowed_origins": "http://traffic.example, http://secondary.example",
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, "http://widget.example http://secondary.example", responseBody["widget_allowed_origins"])
	require.Equal(testingT, "http://traffic.example http://secondary.example", responseBody["traffic_allowed_origins"])

	var createdSite model.Site
	require.NoError(testingT, harness.database.First(&createdSite, "name = ?", "Widget Origins").Error)
	require.Equal(testingT, "http://widget.example http://secondary.example", createdSite.WidgetAllowedOrigins)
	require.Equal(testingT, "http://traffic.example http://secondary.example", createdSite.TrafficAllowedOrigins)
}

func TestCreateSiteAssignsCurrentUserAsOwner(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	payload := map[string]string{
		"name":           "Self Owned",
		"allowed_origin": "http://self.example",
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, testUserEmailAddress, responseBody["owner_email"])
	require.Equal(testingT, float64(0), responseBody["feedback_count"])
	require.Equal(testingT, defaultWidgetTestBubbleSide, responseBody["widget_bubble_side"])
	require.Equal(testingT, float64(defaultWidgetTestBottomOffsetPixels), responseBody["widget_bubble_bottom_offset"])

	var createdSite model.Site
	require.NoError(testingT, harness.database.First(&createdSite, "name = ?", "Self Owned").Error)
	require.Equal(testingT, testUserEmailAddress, createdSite.OwnerEmail)
	require.Equal(testingT, testUserEmailAddress, createdSite.CreatorEmail)
	require.Equal(testingT, defaultWidgetTestBubbleSide, createdSite.WidgetBubbleSide)
	require.Equal(testingT, defaultWidgetTestBottomOffsetPixels, createdSite.WidgetBubbleBottomOffsetPx)
}

func TestCreateSiteAllowsNonAdminToAssignAlternateOwner(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	payload := map[string]string{
		"name":           "Delegated Ownership",
		"allowed_origin": "http://delegated.example",
		"owner_email":    testAlternateOwnerEmailAddress,
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, testAlternateOwnerEmailAddress, responseBody["owner_email"])
	require.Equal(testingT, defaultWidgetTestBubbleSide, responseBody["widget_bubble_side"])
	require.Equal(testingT, float64(defaultWidgetTestBottomOffsetPixels), responseBody["widget_bubble_bottom_offset"])

	var createdSite model.Site
	require.NoError(testingT, harness.database.First(&createdSite, "name = ?", "Delegated Ownership").Error)
	require.Equal(testingT, testAlternateOwnerEmailAddress, createdSite.OwnerEmail)
	require.Equal(testingT, testUserEmailAddress, createdSite.CreatorEmail)
	require.Equal(testingT, defaultWidgetTestBubbleSide, createdSite.WidgetBubbleSide)
	require.Equal(testingT, defaultWidgetTestBottomOffsetPixels, createdSite.WidgetBubbleBottomOffsetPx)
}

func TestCreateSiteRejectsDuplicateAllowedOrigin(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	existingSite := model.Site{
		ID:            storage.NewID(),
		Name:          "Existing Site",
		AllowedOrigin: "https://duplicate.example",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&existingSite).Error)

	payload := map[string]string{
		"name":           "Duplicate Site",
		"allowed_origin": "https://duplicate.example",
		"owner_email":    testAdminEmailAddress,
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusConflict, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeSiteExists, responseBody[jsonErrorKey])
}

func TestCreateSiteRejectsDuplicateAllowedOriginAcrossOriginList(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	existingSite := model.Site{
		ID:            storage.NewID(),
		Name:          "Existing Site",
		AllowedOrigin: "https://duplicate.example",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&existingSite).Error)

	payload := map[string]string{
		"name":           "Duplicate Site",
		"allowed_origin": "https://duplicate.example https://other.example",
		"owner_email":    testAdminEmailAddress,
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusConflict, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeSiteExists, responseBody[jsonErrorKey])
}

func TestCreateSiteAcceptsWidgetPlacementOverrides(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	payload := map[string]any{
		"name":                        "Widget Placement",
		"allowed_origin":              "http://widget-placement.example",
		"widget_bubble_side":          customWidgetTestBubbleSide,
		"widget_bubble_bottom_offset": customWidgetTestBottomOffsetPixels,
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, customWidgetTestBubbleSide, responseBody["widget_bubble_side"])
	require.Equal(testingT, float64(customWidgetTestBottomOffsetPixels), responseBody["widget_bubble_bottom_offset"])

	var createdSite model.Site
	require.NoError(testingT, harness.database.First(&createdSite, "name = ?", "Widget Placement").Error)
	require.Equal(testingT, customWidgetTestBubbleSide, createdSite.WidgetBubbleSide)
	require.Equal(testingT, customWidgetTestBottomOffsetPixels, createdSite.WidgetBubbleBottomOffsetPx)
}

func TestCreateSiteAcceptsWidgetFeedbackVisibilityOverrides(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	payload := map[string]any{
		"name":                          "Widget Visibility",
		"allowed_origin":                "http://widget-visibility.example",
		"widget_show_message_input":     false,
		"widget_show_sentiment_buttons": true,
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, false, responseBody["widget_show_message_input"])
	require.Equal(testingT, true, responseBody["widget_show_sentiment_buttons"])

	var createdSite model.Site
	require.NoError(testingT, harness.database.First(&createdSite, "name = ?", "Widget Visibility").Error)
	require.False(testingT, createdSite.WidgetShowMessageInput)
	require.True(testingT, createdSite.WidgetShowSentimentButtons)
}

func TestCreateSiteRejectsInvalidWidgetPlacement(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	payload := map[string]any{
		"name":                        "Invalid Placement",
		"allowed_origin":              "http://invalid-placement.example",
		"widget_bubble_side":          customWidgetTestBubbleSide,
		"widget_bubble_bottom_offset": -12,
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeInvalidWidgetOffset, responseBody[jsonErrorKey])
}

func TestCreateSiteRejectsHiddenWidgetFeedbackInputs(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	payload := map[string]any{
		"name":                          "Hidden Widget Inputs",
		"allowed_origin":                "http://hidden-widget-inputs.example",
		"widget_show_message_input":     false,
		"widget_show_sentiment_buttons": false,
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeInvalidWidgetVisibility, responseBody[jsonErrorKey])
}

func TestCreateSiteRejectsInvalidWidgetSide(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	payload := map[string]any{
		"name":                        "Invalid Side",
		"allowed_origin":              "http://invalid-side.example",
		"widget_bubble_side":          "center",
		"widget_bubble_bottom_offset": customWidgetTestBottomOffsetPixels,
	}

	recorder, context := newJSONContext(http.MethodPost, "/api/sites", payload)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.CreateSite(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeInvalidWidgetSide, responseBody[jsonErrorKey])
}

func TestUpdateSiteRejectsDuplicateAllowedOrigin(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	targetSite := model.Site{
		ID:            storage.NewID(),
		Name:          "Primary Site",
		AllowedOrigin: "https://primary.example",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&targetSite).Error)

	conflictingSite := model.Site{
		ID:            storage.NewID(),
		Name:          "Existing Site",
		AllowedOrigin: "https://conflict.example",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&conflictingSite).Error)

	payload := map[string]string{
		"allowed_origin": "https://conflict.example",
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+targetSite.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: targetSite.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusConflict, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeSiteExists, responseBody[jsonErrorKey])
}

func TestUpdateSiteRejectsDuplicateAllowedOriginAcrossOriginList(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	targetSite := model.Site{
		ID:            storage.NewID(),
		Name:          "Primary Site",
		AllowedOrigin: "https://primary.example",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&targetSite).Error)

	conflictingSite := model.Site{
		ID:            storage.NewID(),
		Name:          "Existing Site",
		AllowedOrigin: "https://conflict.example https://secondary.example",
		OwnerEmail:    testAdminEmailAddress,
		CreatorEmail:  testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&conflictingSite).Error)

	payload := map[string]string{
		"allowed_origin": "https://primary.example https://conflict.example",
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+targetSite.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: targetSite.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusConflict, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeSiteExists, responseBody[jsonErrorKey])
}

func TestUpdateSiteAllowsOwnerToChangeDetails(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Owner Site",
		AllowedOrigin: "http://owner.example",
		OwnerEmail:    testUserEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]string{
		"name":           "Updated Name",
		"allowed_origin": "http://updated.example",
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, "Updated Name", responseBody["name"])
	require.Equal(testingT, "http://updated.example", responseBody["allowed_origin"])
}

func TestUpdateSitePersistsSubscribeAllowedOrigins(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Subscribe Origin Site",
		AllowedOrigin: "http://owner.example",
		OwnerEmail:    testUserEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]string{
		"subscribe_allowed_origins": "http://newsletter.example, http://secondary.example",
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, "http://newsletter.example http://secondary.example", responseBody["subscribe_allowed_origins"])

	var updatedSite model.Site
	require.NoError(testingT, harness.database.First(&updatedSite, "id = ?", site.ID).Error)
	require.Equal(testingT, "http://newsletter.example http://secondary.example", updatedSite.SubscribeAllowedOrigins)
}

func TestUpdateSitePersistsWidgetAllowedOrigins(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Widget Origin Site",
		AllowedOrigin: "http://owner.example",
		OwnerEmail:    testUserEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]string{
		"widget_allowed_origins": "http://widget.example, http://secondary.example",
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, "http://widget.example http://secondary.example", responseBody["widget_allowed_origins"])

	var updatedSite model.Site
	require.NoError(testingT, harness.database.First(&updatedSite, "id = ?", site.ID).Error)
	require.Equal(testingT, "http://widget.example http://secondary.example", updatedSite.WidgetAllowedOrigins)
}

func TestUpdateSitePersistsTrafficAllowedOrigins(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Traffic Origin Site",
		AllowedOrigin: "http://owner.example",
		OwnerEmail:    testUserEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]string{
		"traffic_allowed_origins": "http://traffic.example, http://secondary.example",
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, "http://traffic.example http://secondary.example", responseBody["traffic_allowed_origins"])

	var updatedSite model.Site
	require.NoError(testingT, harness.database.First(&updatedSite, "id = ?", site.ID).Error)
	require.Equal(testingT, "http://traffic.example http://secondary.example", updatedSite.TrafficAllowedOrigins)
}

func TestUpdateSiteAllowsOwnerToReassignOwnership(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:                         storage.NewID(),
		Name:                       "Reassignable Site",
		AllowedOrigin:              "http://reassign.example",
		OwnerEmail:                 testUserEmailAddress,
		WidgetBubbleSide:           defaultWidgetTestBubbleSide,
		WidgetBubbleBottomOffsetPx: defaultWidgetTestBottomOffsetPixels,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	newOwnerEmail := "new-owner@example.com"
	payload := map[string]string{
		"name":           "Reassignable Site",
		"allowed_origin": "http://reassign.example",
		"owner_email":    newOwnerEmail,
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, newOwnerEmail, responseBody["owner_email"])

	var updatedSite model.Site
	require.NoError(testingT, harness.database.First(&updatedSite, "id = ?", site.ID).Error)
	require.Equal(testingT, newOwnerEmail, updatedSite.OwnerEmail)
}

func TestUpdateSiteAdjustsWidgetPlacement(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:                         storage.NewID(),
		Name:                       "Placement Update",
		AllowedOrigin:              "http://placement-update.example",
		OwnerEmail:                 testUserEmailAddress,
		WidgetBubbleSide:           defaultWidgetTestBubbleSide,
		WidgetBubbleBottomOffsetPx: defaultWidgetTestBottomOffsetPixels,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]any{
		"widget_bubble_side":          customWidgetTestBubbleSide,
		"widget_bubble_bottom_offset": customWidgetTestBottomOffsetPixels,
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, customWidgetTestBubbleSide, responseBody["widget_bubble_side"])
	require.Equal(testingT, float64(customWidgetTestBottomOffsetPixels), responseBody["widget_bubble_bottom_offset"])

	var updatedSite model.Site
	require.NoError(testingT, harness.database.First(&updatedSite, "id = ?", site.ID).Error)
	require.Equal(testingT, customWidgetTestBubbleSide, updatedSite.WidgetBubbleSide)
	require.Equal(testingT, customWidgetTestBottomOffsetPixels, updatedSite.WidgetBubbleBottomOffsetPx)
}

func TestUpdateSiteAdjustsWidgetFeedbackVisibility(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:                         storage.NewID(),
		Name:                       "Visibility Update",
		AllowedOrigin:              "http://visibility-update.example",
		OwnerEmail:                 testUserEmailAddress,
		WidgetBubbleSide:           defaultWidgetTestBubbleSide,
		WidgetBubbleBottomOffsetPx: defaultWidgetTestBottomOffsetPixels,
		WidgetShowMessageInput:     true,
		WidgetShowSentimentButtons: true,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]any{
		"widget_show_message_input":     false,
		"widget_show_sentiment_buttons": true,
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var responseBody map[string]any
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, false, responseBody["widget_show_message_input"])
	require.Equal(testingT, true, responseBody["widget_show_sentiment_buttons"])

	var updatedSite model.Site
	require.NoError(testingT, harness.database.First(&updatedSite, "id = ?", site.ID).Error)
	require.False(testingT, updatedSite.WidgetShowMessageInput)
	require.True(testingT, updatedSite.WidgetShowSentimentButtons)
}

func TestUpdateSiteRejectsInvalidWidgetPlacement(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:                         storage.NewID(),
		Name:                       "Placement Invalid Update",
		AllowedOrigin:              "http://placement-invalid.example",
		OwnerEmail:                 testUserEmailAddress,
		WidgetBubbleSide:           defaultWidgetTestBubbleSide,
		WidgetBubbleBottomOffsetPx: defaultWidgetTestBottomOffsetPixels,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]any{
		"widget_bubble_side":          customWidgetTestBubbleSide,
		"widget_bubble_bottom_offset": 1000,
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeInvalidWidgetOffset, responseBody[jsonErrorKey])
}

func TestUpdateSiteRejectsHiddenWidgetFeedbackInputs(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:                         storage.NewID(),
		Name:                       "Visibility Invalid Update",
		AllowedOrigin:              "http://visibility-invalid-update.example",
		OwnerEmail:                 testUserEmailAddress,
		WidgetBubbleSide:           defaultWidgetTestBubbleSide,
		WidgetBubbleBottomOffsetPx: defaultWidgetTestBottomOffsetPixels,
		WidgetShowMessageInput:     true,
		WidgetShowSentimentButtons: true,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]any{
		"widget_show_message_input":     false,
		"widget_show_sentiment_buttons": false,
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeInvalidWidgetVisibility, responseBody[jsonErrorKey])
}

func TestUpdateSiteRejectsInvalidWidgetSide(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Placement Invalid Side",
		AllowedOrigin: "http://placement-side-invalid.example",
		OwnerEmail:    testUserEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]any{
		"widget_bubble_side":          "center",
		"widget_bubble_bottom_offset": customWidgetTestBottomOffsetPixels,
	}

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.UpdateSite(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)

	var responseBody map[string]string
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &responseBody))
	require.Equal(testingT, errorCodeInvalidWidgetSide, responseBody[jsonErrorKey])
}

func TestDeleteSiteAllowsCreatorWithAlternateOwner(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Creator Managed Site",
		AllowedOrigin: "http://creator-managed.example",
		OwnerEmail:    testAlternateOwnerEmailAddress,
		CreatorEmail:  testUserEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodDelete, "/api/sites/"+site.ID, nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.DeleteSite(context)
	require.Equal(testingT, http.StatusNoContent, recorder.Code)

	var remainingSite model.Site
	require.ErrorIs(testingT, harness.database.First(&remainingSite, "id = ?", site.ID).Error, gorm.ErrRecordNotFound)
}

func TestDeleteSiteRemovesSiteAndFeedback(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Deletable Site",
		AllowedOrigin: "http://delete.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	feedback := model.Feedback{
		ID:      storage.NewID(),
		SiteID:  site.ID,
		Contact: "contact@example.com",
		Message: "Message",
	}
	require.NoError(testingT, harness.database.Create(&feedback).Error)

	recorder, context := newJSONContext(http.MethodDelete, "/api/sites/"+site.ID, nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.DeleteSite(context)
	require.Equal(testingT, http.StatusNoContent, recorder.Code)

	var remainingSite model.Site
	require.ErrorIs(testingT, harness.database.First(&remainingSite, "id = ?", site.ID).Error, gorm.ErrRecordNotFound)

	var remainingFeedback model.Feedback
	require.ErrorIs(testingT, harness.database.First(&remainingFeedback, "id = ?", feedback.ID).Error, gorm.ErrRecordNotFound)
}

func TestDeleteSiteRequiresSiteID(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodDelete, "/api/sites//", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.DeleteSite(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
}

func TestDeleteSiteRequiresAuth(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodDelete, "/api/sites/site-id", nil)
	context.Params = gin.Params{{Key: "id", Value: "site-id"}}

	harness.handlers.DeleteSite(context)
	require.Equal(testingT, http.StatusUnauthorized, recorder.Code)
}

func TestDeleteSiteRejectsUnknownSite(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodDelete, "/api/sites/"+testMissingSubscriberID, nil)
	context.Params = gin.Params{{Key: "id", Value: testMissingSubscriberID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.DeleteSite(context)
	require.Equal(testingT, http.StatusNotFound, recorder.Code)
}

func TestDeleteSitePreventsUnauthorizedUser(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Protected Site",
		AllowedOrigin: "http://protected.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodDelete, "/api/sites/"+site.ID, nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress, Role: api.RoleUser})

	harness.handlers.DeleteSite(context)
	require.Equal(testingT, http.StatusForbidden, recorder.Code)

	var persistedSite model.Site
	require.NoError(testingT, harness.database.First(&persistedSite, "id = ?", site.ID).Error)
}

func TestUserAvatarReturnsStoredImage(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	user := model.User{
		Email:             strings.ToLower(testUserEmailAddress),
		Name:              "Test User",
		AvatarContentType: "image/png",
		AvatarData:        []byte{0x01, 0x02, 0x03},
	}
	require.NoError(testingT, harness.database.Save(&user).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/me/avatar", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress})

	harness.handlers.UserAvatar(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	require.Equal(testingT, "image/png", recorder.Header().Get("Content-Type"))
	require.Equal(testingT, []byte{0x01, 0x02, 0x03}, recorder.Body.Bytes())
}

func TestUserAvatarRequiresAuth(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/me/avatar", nil)
	harness.handlers.UserAvatar(context)
	require.Equal(testingT, http.StatusUnauthorized, recorder.Code)
}

func TestUserAvatarReturnsNotFoundForEmptyEmail(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/me/avatar", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: " ", Role: api.RoleUser})

	harness.handlers.UserAvatar(context)
	require.Equal(testingT, http.StatusNotFound, recorder.Code)
}

func TestUserAvatarReturnsNotFoundWhenMissing(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodGet, "/api/me/avatar", nil)
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testUserEmailAddress})

	harness.handlers.UserAvatar(context)
	require.Equal(testingT, http.StatusNotFound, recorder.Code)
}

func TestListSubscribersReturnsDataForAdmin(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/subscribers", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.ListSubscribers(context)
	})

	site := model.Site{ID: storage.NewID(), Name: "Subs", AllowedOrigin: "http://example.com", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)
	subscriber, subErr := model.NewSubscriber(model.SubscriberInput{
		SiteID: site.ID,
		Email:  "user@example.com",
		Name:   "User",
	})
	require.NoError(testingT, subErr)
	require.NoError(testingT, database.Create(&subscriber).Error)

	request, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/sites/%s/subscribers", site.ID), nil)
	require.NoError(testingT, err)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var response api.SiteSubscribersResponse
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Len(testingT, response.Subscribers, 1)
	require.Equal(testingT, subscriber.Email, response.Subscribers[0].Email)
}

func TestListSubscribersFiltersByQuery(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/subscribers", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.ListSubscribers(context)
	})

	site := model.Site{ID: storage.NewID(), Name: "Subs", AllowedOrigin: "http://example.com", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)
	matchingSubscriber, matchErr := model.NewSubscriber(model.SubscriberInput{
		SiteID: site.ID,
		Email:  "match@example.com",
		Name:   "Match",
	})
	require.NoError(testingT, matchErr)
	require.NoError(testingT, database.Create(&matchingSubscriber).Error)
	otherSubscriber, otherErr := model.NewSubscriber(model.SubscriberInput{
		SiteID: site.ID,
		Email:  "other@example.com",
		Name:   "Other",
	})
	require.NoError(testingT, otherErr)
	require.NoError(testingT, database.Create(&otherSubscriber).Error)

	request, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/sites/%s/subscribers?q=match", site.ID), nil)
	require.NoError(testingT, err)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var response api.SiteSubscribersResponse
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Len(testingT, response.Subscribers, 1)
	require.Equal(testingT, matchingSubscriber.Email, response.Subscribers[0].Email)
}

func TestExportSubscribersReturnsCSV(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/subscribers/export", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.ExportSubscribers(context)
	})

	site := model.Site{ID: storage.NewID(), Name: "Subs", AllowedOrigin: "http://example.com", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)
	subscriber, subErr := model.NewSubscriber(model.SubscriberInput{
		SiteID: site.ID,
		Email:  "csv@example.com",
	})
	require.NoError(testingT, subErr)
	require.NoError(testingT, database.Create(&subscriber).Error)

	request, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/sites/%s/subscribers/export", site.ID), nil)
	require.NoError(testingT, err)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	require.Contains(testingT, recorder.Body.String(), "csv@example.com")
	require.Contains(testingT, recorder.Header().Get("Content-Type"), "text/csv")
}

func TestExportTrafficReturnsIntervalCSV(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/visits/export", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.ExportTraffic(context)
	})

	site := model.Site{ID: storage.NewID(), Name: "Traffic CSV", AllowedOrigin: "http://traffic-csv.example", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)
	startOfToday := time.Now().UTC().Truncate(24 * time.Hour)
	recentVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:           site.ID,
		URL:              "http://traffic-csv.example/recent",
		VisitorID:        storage.NewID(),
		IP:               "127.0.0.1",
		UserAgent:        "-Mozilla/5.0 Firefox/125.0",
		Referrer:         "+referrer",
		ScreenResolution: "1920x1080",
		Viewport:         "1440x900",
		Timezone:         "@timezone",
		Locale:           "en-US",
		GeoSource:        "cloudflare",
		GeoCountry:       "US",
		GeoRegion:        "CA",
		GeoCity:          "San Francisco",
		GeoLatitude:      37.7749,
		GeoLongitude:     -122.4194,
		PageTitle:        "=Recent",
		Occurred:         startOfToday.Add(2 * time.Hour),
	})
	require.NoError(testingT, visitErr)
	oldVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://traffic-csv.example/old",
		VisitorID: storage.NewID(),
		Occurred:  startOfToday.AddDate(0, 0, -31).Add(2 * time.Hour),
	})
	require.NoError(testingT, visitErr)
	botVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://traffic-csv.example/bot",
		VisitorID: storage.NewID(),
		IsBot:     true,
		Occurred:  startOfToday.Add(3 * time.Hour),
	})
	require.NoError(testingT, visitErr)
	require.NoError(testingT, database.Create(&recentVisit).Error)
	require.NoError(testingT, database.Create(&oldVisit).Error)
	require.NoError(testingT, database.Create(&botVisit).Error)

	request, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/sites/%s/visits/export?interval=1day", site.ID), nil)
	require.NoError(testingT, err)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	require.Contains(testingT, recorder.Header().Get("Content-Type"), "text/csv")
	require.Contains(testingT, recorder.Header().Get("Content-Disposition"), "traffic-"+site.ID+"-1day.csv")
	body := recorder.Body.String()
	require.Contains(testingT, body, "occurred_at,url,path,page_title,visitor_id,referrer,ip,country,browser,user_agent,screen_resolution,viewport,timezone_signal,locale_signal,edge_geo_source,edge_geo_country,edge_geo_region,edge_geo_city,edge_geo_latitude,edge_geo_longitude,inferred_location,location_country,location_region,location_city,location_source,location_signal,location_confidence")
	require.Contains(testingT, body, "http://traffic-csv.example/recent")
	require.Contains(testingT, body, "Firefox")
	require.Contains(testingT, body, "en-US")
	require.Contains(testingT, body, "San Francisco")
	require.Contains(testingT, body, "cloudflare")
	require.Contains(testingT, body, "edge_geo")
	require.Contains(testingT, body, "97")
	require.Contains(testingT, body, "'=Recent")
	require.Contains(testingT, body, "'+referrer")
	require.Contains(testingT, body, "'-Mozilla/5.0 Firefox/125.0")
	require.Contains(testingT, body, "'@timezone")
	require.NotContains(testingT, body, "http://traffic-csv.example/old")
	require.NotContains(testingT, body, "http://traffic-csv.example/bot")
}

func TestUpdateSubscriberStatus(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.PATCH("/api/sites/:id/subscribers/:subscriber_id", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.UpdateSubscriberStatus(context)
	})

	site := model.Site{ID: storage.NewID(), Name: "Subs", AllowedOrigin: "http://example.com", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)
	subscriber, subErr := model.NewSubscriber(model.SubscriberInput{
		SiteID: site.ID,
		Email:  "status@example.com",
	})
	require.NoError(testingT, subErr)
	require.NoError(testingT, database.Create(&subscriber).Error)

	body := bytes.NewBufferString(`{"status":"unsubscribed"}`)
	request, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("/api/sites/%s/subscribers/%s", site.ID, subscriber.ID), body)
	require.NoError(testingT, err)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var refreshed model.Subscriber
	require.NoError(testingT, database.First(&refreshed, "id = ?", subscriber.ID).Error)
	require.Equal(testingT, model.SubscriberStatusUnsubscribed, refreshed.Status)
}

func TestUpdateSubscriberStatusRequiresSiteID(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites//subscribers/"+testMissingSubscriberID, nil)
	context.Params = gin.Params{{Key: "subscriber_id", Value: testMissingSubscriberID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.UpdateSubscriberStatus(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
}

func TestUpdateSubscriberStatusRequiresSubscriberID(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Status Missing Subscriber",
		AllowedOrigin: "http://subscriber-id.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID+"/subscribers/", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.UpdateSubscriberStatus(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
}

func TestUpdateSubscriberStatusRejectsInvalidJSON(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Status Invalid JSON",
		AllowedOrigin: "http://invalid-json.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	request := httptest.NewRequest(http.MethodPatch, "/api/sites/"+site.ID+"/subscribers/"+testMissingSubscriberID, strings.NewReader("{"))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = request
	context.Params = gin.Params{{Key: "id", Value: site.ID}, {Key: "subscriber_id", Value: testMissingSubscriberID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.UpdateSubscriberStatus(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
}

func TestUpdateSubscriberStatusRejectsInvalidStatus(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Status Invalid Value",
		AllowedOrigin: "http://invalid-status.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]any{"status": testInvalidSubscriberStatus}
	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID+"/subscribers/"+testMissingSubscriberID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}, {Key: "subscriber_id", Value: testMissingSubscriberID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.UpdateSubscriberStatus(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
}

func TestUpdateSubscriberStatusReturnsNotFound(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Status Missing Subscriber",
		AllowedOrigin: "http://missing-subscriber.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	payload := map[string]any{"status": model.SubscriberStatusConfirmed}
	recorder, context := newJSONContext(http.MethodPatch, "/api/sites/"+site.ID+"/subscribers/"+testMissingSubscriberID, payload)
	context.Params = gin.Params{{Key: "id", Value: site.ID}, {Key: "subscriber_id", Value: testMissingSubscriberID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.UpdateSubscriberStatus(context)
	require.Equal(testingT, http.StatusNotFound, recorder.Code)
}

func TestDeleteSubscriber(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.DELETE("/api/sites/:id/subscribers/:subscriber_id", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.DeleteSubscriber(context)
	})

	site := model.Site{ID: storage.NewID(), Name: "Subs", AllowedOrigin: "http://example.com", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)
	subscriber, subErr := model.NewSubscriber(model.SubscriberInput{
		SiteID: site.ID,
		Email:  "delete@example.com",
	})
	require.NoError(testingT, subErr)
	require.NoError(testingT, database.Create(&subscriber).Error)

	request, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("/api/sites/%s/subscribers/%s", site.ID, subscriber.ID), nil)
	require.NoError(testingT, err)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var remaining int64
	require.NoError(testingT, database.Model(&model.Subscriber{}).Where("site_id = ?", site.ID).Count(&remaining).Error)
	require.Equal(testingT, int64(0), remaining)
}

func TestDeleteSubscriberRequiresSubscriberID(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Missing Delete Subscriber",
		AllowedOrigin: "http://missing-delete.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodDelete, "/api/sites/"+site.ID+"/subscribers/", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.DeleteSubscriber(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
}

func TestDeleteSubscriberReturnsNotFound(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Missing Delete Subscriber",
		AllowedOrigin: "http://missing-delete.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodDelete, "/api/sites/"+site.ID+"/subscribers/"+testMissingSubscriberID, nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}, {Key: "subscriber_id", Value: testMissingSubscriberID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.DeleteSubscriber(context)
	require.Equal(testingT, http.StatusNotFound, recorder.Code)
}

func TestVisitStatsRequiresAuth(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/visits/stats", func(context *gin.Context) {
		siteHandlers.VisitStats(context)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/sites/123/visits/stats", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(testingT, http.StatusUnauthorized, rec.Code)
}

func TestVisitStatsReturnsCounts(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	site := model.Site{ID: storage.NewID(), Name: "Stats", AllowedOrigin: "http://example.com", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)
	visit, _ := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/page",
		VisitorID: storage.NewID(),
		IP:        "127.0.0.1",
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
		Referrer:  "http://example.com/",
	})
	require.NoError(testingT, database.Create(&visit).Error)

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/visits/stats", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.VisitStats(context)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/sites/"+site.ID+"/visits/stats", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(testingT, http.StatusOK, rec.Code)
	var payload api.VisitStatsResponse
	require.NoError(testingT, json.Unmarshal(rec.Body.Bytes(), &payload))
	require.Equal(testingT, int64(1), payload.VisitCount)
	require.Equal(testingT, int64(1), payload.UniqueVisitorCount)
	require.Len(testingT, payload.RecentVisits, 1)
	require.Equal(testingT, visit.URL, payload.RecentVisits[0].URL)
	require.Equal(testingT, visit.IP, payload.RecentVisits[0].IP)
	require.Equal(testingT, "Local network", payload.RecentVisits[0].Country)
	require.Equal(testingT, "Google Chrome", payload.RecentVisits[0].Browser)
}

func TestVisitStatsAppliesTrafficInterval(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{ID: storage.NewID(), Name: "Stats Interval", AllowedOrigin: "http://interval.example", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, harness.database.Create(&site).Error)
	now := time.Now().UTC()
	recentVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://interval.example/recent",
		VisitorID: storage.NewID(),
		Occurred:  now.Add(-23 * time.Hour),
	})
	require.NoError(testingT, visitErr)
	oldVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://interval.example/old",
		VisitorID: storage.NewID(),
		Occurred:  now.Add(-25 * time.Hour),
	})
	require.NoError(testingT, visitErr)
	require.NoError(testingT, harness.database.Create(&recentVisit).Error)
	require.NoError(testingT, harness.database.Create(&oldVisit).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/stats?interval=1day", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.VisitStats(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	var payload api.VisitStatsResponse
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &payload))
	require.Equal(testingT, "1day", payload.Interval)
	require.Equal(testingT, int64(1), payload.VisitCount)
	require.Equal(testingT, int64(1), payload.UniqueVisitorCount)
	require.Len(testingT, payload.TopPages, 1)
	require.Equal(testingT, "/recent", payload.TopPages[0].Path)
	require.Len(testingT, payload.RecentVisits, 1)
	require.Equal(testingT, recentVisit.URL, payload.RecentVisits[0].URL)
}

func TestVisitStatsReturnsErrorOnVisitCount(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Visit Count Error",
		AllowedOrigin: "http://visit-count-error.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	statsProvider := &failingStatsProvider{visitCountError: errors.New(testStatsErrorMessage)}
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testWidgetBaseURL, nil, statsProvider, nil)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/stats", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	handlers.VisitStats(context)
	require.Equal(testingT, http.StatusInternalServerError, recorder.Code)
}

func TestVisitStatsReturnsErrorOnUniqueVisitorCount(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Unique Count Error",
		AllowedOrigin: "http://unique-count-error.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	statsProvider := &failingStatsProvider{uniqueVisitorCountError: errors.New(testStatsErrorMessage)}
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testWidgetBaseURL, nil, statsProvider, nil)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/stats", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	handlers.VisitStats(context)
	require.Equal(testingT, http.StatusInternalServerError, recorder.Code)
}

func TestVisitStatsReturnsErrorOnTopPages(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)

	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Top Pages Error",
		AllowedOrigin: "http://top-pages-error.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	statsProvider := &failingStatsProvider{topPagesError: errors.New(testStatsErrorMessage)}
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testWidgetBaseURL, nil, statsProvider, nil)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/stats", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	handlers.VisitStats(context)
	require.Equal(testingT, http.StatusInternalServerError, recorder.Code)
}

func TestVisitTrendRequiresAuth(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/visits/trend", func(context *gin.Context) {
		siteHandlers.VisitTrend(context)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/sites/123/visits/trend", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(testingT, http.StatusUnauthorized, rec.Code)
}

func TestVisitTrendReturnsSevenDayTrend(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	site := model.Site{ID: storage.NewID(), Name: "Trend", AllowedOrigin: "http://example.com", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)
	startOfToday := time.Now().UTC().Truncate(24 * time.Hour)
	yesterday := startOfToday.AddDate(0, 0, -1)

	yesterdayVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/yesterday",
		VisitorID: storage.NewID(),
		Occurred:  yesterday.Add(2 * time.Hour),
		IsBot:     false,
	})
	require.NoError(testingT, visitErr)
	todayVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/today",
		VisitorID: storage.NewID(),
		Occurred:  startOfToday.Add(3 * time.Hour),
		IsBot:     false,
	})
	require.NoError(testingT, visitErr)
	todayBotVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/today",
		VisitorID: storage.NewID(),
		Occurred:  startOfToday.Add(4 * time.Hour),
		IsBot:     true,
	})
	require.NoError(testingT, visitErr)
	require.NoError(testingT, database.Create(&yesterdayVisit).Error)
	require.NoError(testingT, database.Create(&todayVisit).Error)
	require.NoError(testingT, database.Create(&todayBotVisit).Error)

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/visits/trend", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.VisitTrend(context)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/sites/"+site.ID+"/visits/trend", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(testingT, http.StatusOK, rec.Code)

	var payload api.VisitTrendResponse
	require.NoError(testingT, json.Unmarshal(rec.Body.Bytes(), &payload))
	require.Equal(testingT, site.ID, payload.SiteID)
	require.Equal(testingT, 7, payload.Days)
	require.Len(testingT, payload.Trend, 7)

	trendByDate := make(map[string]api.VisitTrendPoint, len(payload.Trend))
	for _, point := range payload.Trend {
		trendByDate[point.Date] = point
	}
	require.Equal(testingT, int64(1), trendByDate[yesterday.Format("2006-01-02")].PageViews)
	require.Equal(testingT, int64(1), trendByDate[yesterday.Format("2006-01-02")].UniqueVisitors)
	require.Equal(testingT, int64(1), trendByDate[startOfToday.Format("2006-01-02")].PageViews)
	require.Equal(testingT, int64(1), trendByDate[startOfToday.Format("2006-01-02")].UniqueVisitors)
}

func TestVisitTrendRejectsInvalidDays(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Invalid Days",
		AllowedOrigin: "http://trend-invalid.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/trend?days=0", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.VisitTrend(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
	require.Contains(testingT, recorder.Body.String(), "invalid_days")
}

func TestVisitTrendReturnsErrorOnProviderFailure(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Trend Error",
		AllowedOrigin: "http://trend-error.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	statsProvider := &failingStatsProvider{visitTrendError: errors.New(testStatsErrorMessage)}
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testWidgetBaseURL, nil, statsProvider, nil)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/trend", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	handlers.VisitTrend(context)
	require.Equal(testingT, http.StatusInternalServerError, recorder.Code)
}

func TestVisitAttributionRequiresAuth(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/visits/attribution", func(context *gin.Context) {
		siteHandlers.VisitAttribution(context)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/sites/123/visits/attribution", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(testingT, http.StatusUnauthorized, rec.Code)
}

func TestVisitAttributionReturnsBreakdown(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	site := model.Site{ID: storage.NewID(), Name: "Attribution", AllowedOrigin: "http://example.com", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)

	adVisitOne, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/pricing?utm_source=google&utm_medium=cpc&utm_campaign=spring_launch",
		VisitorID: storage.NewID(),
		IsBot:     false,
	})
	require.NoError(testingT, visitErr)
	adVisitTwo, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/signup?utm_source=google&utm_medium=cpc&utm_campaign=spring_launch",
		VisitorID: storage.NewID(),
		IsBot:     false,
	})
	require.NoError(testingT, visitErr)
	referralVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/blog",
		Referrer:  "https://news.ycombinator.com/item?id=1",
		VisitorID: storage.NewID(),
		IsBot:     false,
	})
	require.NoError(testingT, visitErr)
	directVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/contact",
		VisitorID: storage.NewID(),
		IsBot:     false,
	})
	require.NoError(testingT, visitErr)
	botVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/crawler?utm_source=botnet&utm_medium=automation&utm_campaign=crawl",
		VisitorID: storage.NewID(),
		IsBot:     true,
	})
	require.NoError(testingT, visitErr)
	require.NoError(testingT, database.Create(&adVisitOne).Error)
	require.NoError(testingT, database.Create(&adVisitTwo).Error)
	require.NoError(testingT, database.Create(&referralVisit).Error)
	require.NoError(testingT, database.Create(&directVisit).Error)
	require.NoError(testingT, database.Create(&botVisit).Error)

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/visits/attribution", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.VisitAttribution(context)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/sites/"+site.ID+"/visits/attribution", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(testingT, http.StatusOK, rec.Code)

	var payload api.VisitAttributionResponse
	require.NoError(testingT, json.Unmarshal(rec.Body.Bytes(), &payload))
	require.Equal(testingT, site.ID, payload.SiteID)
	require.Equal(testingT, 10, payload.Limit)

	sourcesByValue := make(map[string]api.AttributionPoint, len(payload.Sources))
	for _, point := range payload.Sources {
		sourcesByValue[point.Value] = point
	}
	require.Equal(testingT, int64(2), sourcesByValue["google"].VisitCount)
	require.Equal(testingT, int64(1), sourcesByValue["news.ycombinator.com"].VisitCount)
	require.Equal(testingT, int64(1), sourcesByValue["direct"].VisitCount)
	_, hasBotSource := sourcesByValue["botnet"]
	require.False(testingT, hasBotSource)

	mediumsByValue := make(map[string]api.AttributionPoint, len(payload.Mediums))
	for _, point := range payload.Mediums {
		mediumsByValue[point.Value] = point
	}
	require.Equal(testingT, int64(2), mediumsByValue["cpc"].VisitCount)
	require.Equal(testingT, int64(1), mediumsByValue["referral"].VisitCount)
	require.Equal(testingT, int64(1), mediumsByValue["direct"].VisitCount)
	_, hasBotMedium := mediumsByValue["automation"]
	require.False(testingT, hasBotMedium)

	campaignsByValue := make(map[string]api.AttributionPoint, len(payload.Campaigns))
	for _, point := range payload.Campaigns {
		campaignsByValue[point.Value] = point
	}
	require.Equal(testingT, int64(2), campaignsByValue["spring_launch"].VisitCount)
	require.Equal(testingT, int64(2), campaignsByValue["none"].VisitCount)
	_, hasBotCampaign := campaignsByValue["crawl"]
	require.False(testingT, hasBotCampaign)
}

func TestVisitAttributionRejectsInvalidLimit(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Invalid Attribution Limit",
		AllowedOrigin: "http://attribution-invalid.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/attribution?limit=0", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.VisitAttribution(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
	require.Contains(testingT, recorder.Body.String(), "invalid_limit")
}

func TestVisitAttributionReturnsErrorOnProviderFailure(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Attribution Error",
		AllowedOrigin: "http://attribution-error.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	statsProvider := &failingStatsProvider{visitAttributionError: errors.New(testStatsErrorMessage)}
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testWidgetBaseURL, nil, statsProvider, nil)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/attribution", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	handlers.VisitAttribution(context)
	require.Equal(testingT, http.StatusInternalServerError, recorder.Code)
}

func TestVisitEngagementRequiresAuth(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/visits/engagement", func(context *gin.Context) {
		siteHandlers.VisitEngagement(context)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/sites/123/visits/engagement", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(testingT, http.StatusUnauthorized, rec.Code)
}

func TestVisitEngagementReturnsMetrics(testingT *testing.T) {
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, err := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, err)
	require.NoError(testingT, storage.AutoMigrate(database))

	site := model.Site{ID: storage.NewID(), Name: "Engagement", AllowedOrigin: "http://example.com", OwnerEmail: testAdminEmailAddress, CreatorEmail: testAdminEmailAddress}
	require.NoError(testingT, database.Create(&site).Error)
	startOfToday := time.Now().UTC().Truncate(24 * time.Hour)

	visitorOneVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/one",
		VisitorID: "11111111-1111-1111-1111-111111111111",
		Occurred:  startOfToday.Add(2 * time.Hour),
		IsBot:     false,
	})
	require.NoError(testingT, visitErr)
	visitorTwoVisitOne, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/two-a",
		VisitorID: "22222222-2222-2222-2222-222222222222",
		Occurred:  startOfToday.Add(3 * time.Hour),
		IsBot:     false,
	})
	require.NoError(testingT, visitErr)
	visitorTwoVisitTwo, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/two-b",
		VisitorID: "22222222-2222-2222-2222-222222222222",
		Occurred:  startOfToday.Add(3*time.Hour + 10*time.Second),
		IsBot:     false,
	})
	require.NoError(testingT, visitErr)
	botVisit, visitErr := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:    site.ID,
		URL:       "http://example.com/bot",
		VisitorID: "33333333-3333-3333-3333-333333333333",
		Occurred:  startOfToday.Add(4 * time.Hour),
		IsBot:     true,
	})
	require.NoError(testingT, visitErr)

	require.NoError(testingT, database.Create(&visitorOneVisit).Error)
	require.NoError(testingT, database.Create(&visitorTwoVisitOne).Error)
	require.NoError(testingT, database.Create(&visitorTwoVisitTwo).Error)
	require.NoError(testingT, database.Create(&botVisit).Error)

	router := gin.New()
	router.Use(gin.Recovery())
	feedbackBroadcaster := api.NewFeedbackEventBroadcaster()
	siteHandlers := api.NewSiteHandlers(database, zap.NewNop(), testWidgetBaseURL, nil, nil, feedbackBroadcaster)
	router.GET("/api/sites/:id/visits/engagement", func(context *gin.Context) {
		context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})
		siteHandlers.VisitEngagement(context)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/sites/"+site.ID+"/visits/engagement", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(testingT, http.StatusOK, rec.Code)

	var payload api.VisitEngagementResponse
	require.NoError(testingT, json.Unmarshal(rec.Body.Bytes(), &payload))
	require.Equal(testingT, site.ID, payload.SiteID)
	require.Equal(testingT, 30, payload.Days)
	require.Equal(testingT, int64(2), payload.TrackedVisitorCount)
	require.Equal(testingT, int64(1), payload.ReturningVisitorCount)
	require.Equal(testingT, 0.5, payload.ReturningVisitorRate)
	require.Equal(testingT, 1.5, payload.AveragePagesPerVisitor)
	require.Equal(testingT, int64(1), payload.DepthDistribution.SinglePage)
	require.Equal(testingT, int64(1), payload.DepthDistribution.TwoToThreePages)
	require.Equal(testingT, int64(0), payload.DepthDistribution.FourToSevenPages)
	require.Equal(testingT, int64(0), payload.DepthDistribution.EightOrMorePages)
	require.Equal(testingT, int64(2), payload.ObservedTimeDistribution.UnderThirtySeconds)
	require.Equal(testingT, int64(0), payload.ObservedTimeDistribution.ThirtyToOneNineteenSeconds)
	require.Equal(testingT, int64(0), payload.ObservedTimeDistribution.OneTwentyToFiveNinetyNineSeconds)
	require.Equal(testingT, int64(0), payload.ObservedTimeDistribution.SixHundredOrMoreSeconds)
}

func TestVisitEngagementRejectsInvalidDays(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Invalid Engagement Days",
		AllowedOrigin: "http://engagement-invalid.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/engagement?days=0", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.VisitEngagement(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
	require.Contains(testingT, recorder.Body.String(), "invalid_days")
}

func TestVisitEngagementReturnsErrorOnProviderFailure(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Engagement Error",
		AllowedOrigin: "http://engagement-error.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	statsProvider := &failingStatsProvider{visitEngagementError: errors.New(testStatsErrorMessage)}
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testWidgetBaseURL, nil, statsProvider, nil)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/engagement", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	handlers.VisitEngagement(context)
	require.Equal(testingT, http.StatusInternalServerError, recorder.Code)
}

func TestDeviceBreakdownRequiresAuth(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Device Auth",
		AllowedOrigin: "http://device-auth.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/devices", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}

	harness.handlers.DeviceBreakdown(context)
	require.Equal(testingT, http.StatusUnauthorized, recorder.Code)
}

func TestDeviceBreakdownReturnsBreakdown(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Device Breakdown",
		AllowedOrigin: "http://device-breakdown.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	mobileVisit, err := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:           site.ID,
		URL:              "https://device-breakdown.example/mobile",
		Viewport:         "375x667",
		ScreenResolution: "750x1334",
		Occurred:         time.Now().UTC(),
	})
	require.NoError(testingT, err)
	desktopVisit, err := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:           site.ID,
		URL:              "https://device-breakdown.example/desktop",
		Viewport:         "1440x900",
		ScreenResolution: "1920x1080",
		Occurred:         time.Now().UTC(),
	})
	require.NoError(testingT, err)
	require.NoError(testingT, harness.database.Create(&mobileVisit).Error)
	require.NoError(testingT, harness.database.Create(&desktopVisit).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/devices", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.DeviceBreakdown(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var response api.DeviceBreakdownResponse
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Equal(testingT, site.ID, response.SiteID)
	require.Equal(testingT, 10, response.Limit)
	require.NotEmpty(testingT, response.DeviceTypes)
	require.NotEmpty(testingT, response.TopResolutions)
	require.NotEmpty(testingT, response.TopViewports)
}

func TestDeviceBreakdownRejectsInvalidLimit(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Device Limit",
		AllowedOrigin: "http://device-limit.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/devices?limit=0", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.DeviceBreakdown(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
	require.Contains(testingT, recorder.Body.String(), "invalid_limit")
}

func TestDeviceBreakdownReturnsErrorOnProviderFailure(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Device Error",
		AllowedOrigin: "http://device-error.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	statsProvider := &failingStatsProvider{deviceBreakdownError: errors.New(testStatsErrorMessage)}
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testWidgetBaseURL, nil, statsProvider, nil)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/devices", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	handlers.DeviceBreakdown(context)
	require.Equal(testingT, http.StatusInternalServerError, recorder.Code)
}

func TestLocationDistributionRequiresAuth(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Location Auth",
		AllowedOrigin: "http://location-auth.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/locations", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}

	harness.handlers.LocationDistribution(context)
	require.Equal(testingT, http.StatusUnauthorized, recorder.Code)
}

func TestLocationDistributionReturnsLocations(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Location Distribution",
		AllowedOrigin: "http://location-dist.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	visitNY, err := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:   site.ID,
		URL:      "https://location-dist.example/page",
		Timezone: "America/New_York",
		Occurred: time.Now().UTC(),
	})
	require.NoError(testingT, err)
	visitLondon, err := model.NewSiteVisit(model.SiteVisitInput{
		SiteID:   site.ID,
		URL:      "https://location-dist.example/other",
		Timezone: "Europe/London",
		Occurred: time.Now().UTC(),
	})
	require.NoError(testingT, err)
	require.NoError(testingT, harness.database.Create(&visitNY).Error)
	require.NoError(testingT, harness.database.Create(&visitLondon).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/locations", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.LocationDistribution(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)

	var response api.LocationDistributionResponse
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Equal(testingT, site.ID, response.SiteID)
	require.Equal(testingT, 10, response.Limit)
	require.Len(testingT, response.Locations, 2)
	require.Equal(testingT, "London", response.Locations[0].Label)
	require.Equal(testingT, "timezone", response.Locations[0].Source)
	require.Equal(testingT, "Europe/London", response.Locations[0].Signal)
	require.Equal(testingT, "New York", response.Locations[1].Label)
	require.Equal(testingT, "timezone", response.Locations[1].Source)
	require.Equal(testingT, "America/New_York", response.Locations[1].Signal)
}

func TestLocationDistributionRejectsInvalidLimit(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Location Limit",
		AllowedOrigin: "http://location-limit.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/locations?limit=0", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	harness.handlers.LocationDistribution(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
	require.Contains(testingT, recorder.Body.String(), "invalid_limit")
}

func TestLocationDistributionReturnsErrorOnProviderFailure(testingT *testing.T) {
	harness := newSiteTestHarness(testingT)
	site := model.Site{
		ID:            storage.NewID(),
		Name:          "Location Error",
		AllowedOrigin: "http://location-error.example",
		OwnerEmail:    testAdminEmailAddress,
	}
	require.NoError(testingT, harness.database.Create(&site).Error)

	statsProvider := &failingStatsProvider{locationDistributionError: errors.New(testStatsErrorMessage)}
	handlers := api.NewSiteHandlers(harness.database, zap.NewNop(), testWidgetBaseURL, nil, statsProvider, nil)

	recorder, context := newJSONContext(http.MethodGet, "/api/sites/"+site.ID+"/visits/locations", nil)
	context.Params = gin.Params{{Key: "id", Value: site.ID}}
	context.Set(testSessionContextKey, &api.CurrentUser{Email: testAdminEmailAddress, Role: api.RoleAdmin})

	handlers.LocationDistribution(context)
	require.Equal(testingT, http.StatusInternalServerError, recorder.Code)
}

func newJSONContext(method string, path string, body any) (*httptest.ResponseRecorder, *gin.Context) {
	recorder := httptest.NewRecorder()
	var requestBody *bytes.Reader
	if body != nil {
		encoded, _ := json.Marshal(body)
		requestBody = bytes.NewReader(encoded)
	} else {
		requestBody = bytes.NewReader(nil)
	}

	request := httptest.NewRequest(method, path, requestBody)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	context, _ := gin.CreateTestContext(recorder)
	context.Request = request
	return recorder, context
}
