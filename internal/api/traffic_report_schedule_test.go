package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/MarkoPoloResearchLab/loopaware/internal/model"
	"github.com/MarkoPoloResearchLab/loopaware/internal/storage"
	"github.com/MarkoPoloResearchLab/loopaware/internal/testutil"
)

const (
	testTrafficReportSiteID          = "traffic-report-site-id"
	testTrafficReportSiteName        = "Traffic Report Site"
	testTrafficReportOwnerEmail      = "traffic-owner@example.com"
	testTrafficReportOtherEmail      = "traffic-other@example.com"
	testTrafficReportRecipient       = "reports@example.com"
	testTrafficReportTeamEmail       = "traffic-team@example.com"
	testTrafficReportSecondTeamEmail = "traffic-team-two@example.com"
	testTrafficReportAllowedOrigin   = "https://traffic-report.example.com"
	testTrafficReportPath            = "/api/sites/" + testTrafficReportSiteID + "/traffic-report-schedule"
	testTrafficReportTestPath        = "/api/sites/" + testTrafficReportSiteID + "/traffic-report-schedule/test"
)

type trafficReportHarness struct {
	handlers    *TrafficReportHandlers
	database    *gorm.DB
	stats       *recordingTrafficReportStatsProvider
	emailSender *recordingTrafficReportEmailSender
}

type recordingTrafficReportEmailSender struct {
	calls             []trafficReportEmailCall
	err               error
	errorsByRecipient map[string]error
}

type trafficReportEmailCall struct {
	recipient string
	subject   string
	message   string
}

func (sender *recordingTrafficReportEmailSender) SendEmail(_ context.Context, recipient string, subject string, message string) error {
	sender.calls = append(sender.calls, trafficReportEmailCall{recipient: recipient, subject: subject, message: message})
	if sendErr, exists := sender.errorsByRecipient[recipient]; exists {
		return sendErr
	}
	return sender.err
}

type recordingTrafficReportStatsProvider struct {
	trend                  []DailyVisitTrendStat
	visitCount             int64
	visitCountDays         int
	uniqueVisitorCount     int64
	uniqueVisitorCountDays int
	topPages               []TopPageStat
	topPagesDays           int
	topPagesLimit          int
	devices                DeviceBreakdownStat
	deviceDays             int
	deviceLimit            int
	locations              LocationReport
	locationDays           int
	locationLimit          int
}

func (provider *recordingTrafficReportStatsProvider) ResolveVisitLocation(visit model.SiteVisit) (LocationDistributionStat, error) {
	return inferVisitLocation(visitSignals(visit), nil)
}

func (provider *recordingTrafficReportStatsProvider) FeedbackCount(context.Context, string) (int64, error) {
	return 0, nil
}

func (provider *recordingTrafficReportStatsProvider) SubscriberCount(context.Context, string) (int64, error) {
	return 0, nil
}

func (provider *recordingTrafficReportStatsProvider) VisitCount(context.Context, string) (int64, error) {
	return provider.visitCount, nil
}

func (provider *recordingTrafficReportStatsProvider) VisitCountForDays(_ context.Context, _ string, days int) (int64, error) {
	provider.visitCountDays = days
	return provider.visitCount, nil
}

func (provider *recordingTrafficReportStatsProvider) UniqueVisitorCount(context.Context, string) (int64, error) {
	return provider.uniqueVisitorCount, nil
}

func (provider *recordingTrafficReportStatsProvider) UniqueVisitorCountForDays(_ context.Context, _ string, days int) (int64, error) {
	provider.uniqueVisitorCountDays = days
	return provider.uniqueVisitorCount, nil
}

func (provider *recordingTrafficReportStatsProvider) TopPages(context.Context, string, int, TrafficSort) ([]TopPageStat, error) {
	return provider.topPages, nil
}

func (provider *recordingTrafficReportStatsProvider) TopPagesForDays(_ context.Context, _ string, days int, limit int, sortOrder TrafficSort) ([]TopPageStat, error) {
	provider.topPagesDays = days
	provider.topPagesLimit = limit
	return provider.topPages, nil
}

func (provider *recordingTrafficReportStatsProvider) VisitTrend(context.Context, string, int) ([]DailyVisitTrendStat, error) {
	return provider.trend, nil
}

func (provider *recordingTrafficReportStatsProvider) VisitTrendAll(context.Context, string) ([]DailyVisitTrendStat, error) {
	return provider.trend, nil
}

func (provider *recordingTrafficReportStatsProvider) VisitAttribution(context.Context, string, int, TrafficSort) (VisitAttributionBreakdown, error) {
	return VisitAttributionBreakdown{}, nil
}

func (provider *recordingTrafficReportStatsProvider) VisitAttributionForDays(context.Context, string, int, int, TrafficSort) (VisitAttributionBreakdown, error) {
	return VisitAttributionBreakdown{}, nil
}

func (provider *recordingTrafficReportStatsProvider) VisitEngagement(context.Context, string, int) (VisitEngagementStat, error) {
	return VisitEngagementStat{}, nil
}

func (provider *recordingTrafficReportStatsProvider) VisitEngagementAll(context.Context, string) (VisitEngagementStat, error) {
	return VisitEngagementStat{}, nil
}

func (provider *recordingTrafficReportStatsProvider) DeviceBreakdown(context.Context, string, int, TrafficSort) (DeviceBreakdownStat, error) {
	return provider.devices, nil
}

func (provider *recordingTrafficReportStatsProvider) DeviceBreakdownForDays(_ context.Context, _ string, days int, limit int, sortOrder TrafficSort) (DeviceBreakdownStat, error) {
	provider.deviceDays = days
	provider.deviceLimit = limit
	return provider.devices, nil
}

func (provider *recordingTrafficReportStatsProvider) LocationDistribution(context.Context, string, int, TrafficSort) (LocationReport, error) {
	return provider.locations, nil
}

func (provider *recordingTrafficReportStatsProvider) LocationDistributionForDays(_ context.Context, _ string, days int, limit int, sortOrder TrafficSort) (LocationReport, error) {
	provider.locationDays = days
	provider.locationLimit = limit
	return provider.locations, nil
}

func buildTrafficReportHarness(testingT *testing.T, emailEnabled bool) trafficReportHarness {
	testingT.Helper()
	gin.SetMode(gin.TestMode)
	sqliteDatabase := testutil.NewSQLiteTestDatabase(testingT)
	database, openErr := storage.OpenDatabase(sqliteDatabase.Configuration())
	require.NoError(testingT, openErr)
	database = testutil.ConfigureDatabaseLogger(testingT, database)
	require.NoError(testingT, storage.AutoMigrate(database))

	stats := &recordingTrafficReportStatsProvider{
		trend: []DailyVisitTrendStat{
			{Date: time.Date(2026, time.April, 22, 0, 0, 0, 0, time.UTC), PageViews: 5, UniqueVisitors: 3},
			{Date: time.Date(2026, time.April, 23, 0, 0, 0, 0, time.UTC), PageViews: 7, UniqueVisitors: 4},
		},
		visitCount:         12,
		uniqueVisitorCount: 7,
		topPages: []TopPageStat{
			{Path: "/pricing", VisitCount: 6},
			{Path: "/docs", VisitCount: 3},
		},
		devices: DeviceBreakdownStat{
			DeviceTypes: []DeviceTypeStat{{DeviceType: "desktop", VisitCount: 8}},
		},
		locations: LocationReport{Locations: []LocationDistributionStat{
			{Label: "Los Angeles", Source: locationSourceTimezone, Signal: "America/Los_Angeles", VisitCount: 9},
		}},
	}
	emailSender := &recordingTrafficReportEmailSender{}
	handlers := NewTrafficReportHandlers(database, zap.NewNop(), stats, emailSender, emailEnabled)
	handlers.now = func() time.Time {
		return time.Date(2026, time.April, 23, 16, 0, 0, 0, time.UTC)
	}
	return trafficReportHarness{handlers: handlers, database: database, stats: stats, emailSender: emailSender}
}

func buildTrafficReportContext(method string, path string, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	if len(body) > 0 {
		request.Header.Set("Content-Type", "application/json")
	}
	context.Request = request
	return context, recorder
}

func insertTrafficReportSite(testingT *testing.T, database *gorm.DB) {
	testingT.Helper()
	site := model.Site{
		ID:            testTrafficReportSiteID,
		Name:          testTrafficReportSiteName,
		AllowedOrigin: testTrafficReportAllowedOrigin,
		OwnerEmail:    testTrafficReportOwnerEmail,
		CreatorEmail:  testTrafficReportOwnerEmail,
	}
	require.NoError(testingT, database.Create(&site).Error)
}

func insertTrafficReportTeamMember(testingT *testing.T, database *gorm.DB, email string) model.SiteTeamMember {
	testingT.Helper()
	teamMember, teamMemberErr := model.NewSiteTeamMember(model.SiteTeamMemberInput{
		SiteID:       testTrafficReportSiteID,
		Email:        email,
		AddedByEmail: testTrafficReportOwnerEmail,
	})
	require.NoError(testingT, teamMemberErr)
	require.NoError(testingT, database.Create(&teamMember).Error)
	return teamMember
}

func setTrafficReportUser(context *gin.Context, email string) {
	context.Set(contextKeyCurrentUser, &CurrentUser{Email: email, Role: RoleUser})
	context.Params = gin.Params{{Key: "id", Value: testTrafficReportSiteID}}
}

func decodeTrafficReportSchedule(testingT *testing.T, recorder *httptest.ResponseRecorder) trafficReportScheduleResponse {
	testingT.Helper()
	var response trafficReportScheduleResponse
	require.NoError(testingT, json.Unmarshal(recorder.Body.Bytes(), &response))
	return response
}

func marshalTrafficReportSchedule(testingT *testing.T, payload trafficReportScheduleRequest) []byte {
	testingT.Helper()
	body, marshalErr := json.Marshal(payload)
	require.NoError(testingT, marshalErr)
	return body
}

func TestGetTrafficReportScheduleReturnsDefaults(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	context, recorder := buildTrafficReportContext(http.MethodGet, testTrafficReportPath, nil)
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.GetSchedule(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	response := decodeTrafficReportSchedule(testingT, recorder)
	require.Equal(testingT, testTrafficReportSiteID, response.SiteID)
	require.False(testingT, response.Enabled)
	require.Equal(testingT, model.TrafficReportFrequencyDaily, response.Frequency)
	require.Equal(testingT, testTrafficReportOwnerEmail, response.RecipientEmail)
	require.Equal(testingT, model.DefaultTrafficReportTimezone, response.Timezone)
	require.True(testingT, response.EmailEnabled)
	require.Positive(testingT, response.NextSendAt)
}

func TestSaveTrafficReportSchedulePersistsValues(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	hour := 14
	minute := 30
	weekday := int(time.Friday)
	monthDay := 12
	payload := trafficReportScheduleRequest{
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyWeekly,
		RecipientEmail: testTrafficReportRecipient,
		Timezone:       "America/New_York",
		SendHour:       &hour,
		SendMinute:     &minute,
		Weekday:        &weekday,
		MonthDay:       &monthDay,
	}
	context, recorder := buildTrafficReportContext(http.MethodPut, testTrafficReportPath, marshalTrafficReportSchedule(testingT, payload))
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SaveSchedule(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	response := decodeTrafficReportSchedule(testingT, recorder)
	require.True(testingT, response.Enabled)
	require.Equal(testingT, model.TrafficReportFrequencyWeekly, response.Frequency)
	require.Equal(testingT, testTrafficReportOwnerEmail, response.RecipientEmail)
	require.Equal(testingT, "America/New_York", response.Timezone)
	require.Equal(testingT, hour, response.SendHour)
	require.Equal(testingT, minute, response.SendMinute)
	require.Equal(testingT, weekday, response.Weekday)
	require.Equal(testingT, monthDay, response.MonthDay)

	var stored model.TrafficReportSchedule
	require.NoError(testingT, harness.database.First(&stored, "site_id = ?", testTrafficReportSiteID).Error)
	require.True(testingT, stored.Enabled)
	require.Equal(testingT, testTrafficReportOwnerEmail, stored.RecipientEmail)
	require.False(testingT, stored.NextSendAt.IsZero())
}

func TestSaveTrafficReportSchedulePersistsSelectedTeamRecipients(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	insertTrafficReportTeamMember(testingT, harness.database, testTrafficReportTeamEmail)
	payload := trafficReportScheduleRequest{
		Enabled:         true,
		Frequency:       model.TrafficReportFrequencyDaily,
		RecipientMode:   model.TrafficReportRecipientModeSelected,
		RecipientEmails: []string{strings.ToUpper(testTrafficReportTeamEmail), testTrafficReportTeamEmail},
		Timezone:        model.DefaultTrafficReportTimezone,
	}
	context, recorder := buildTrafficReportContext(http.MethodPut, testTrafficReportPath, marshalTrafficReportSchedule(testingT, payload))
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SaveSchedule(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	response := decodeTrafficReportSchedule(testingT, recorder)
	require.Equal(testingT, model.TrafficReportRecipientModeSelected, response.RecipientMode)
	require.Equal(testingT, []string{testTrafficReportTeamEmail}, response.RecipientEmails)

	var stored model.TrafficReportSchedule
	require.NoError(testingT, harness.database.First(&stored, "site_id = ?", testTrafficReportSiteID).Error)
	require.Equal(testingT, model.TrafficReportRecipientModeSelected, stored.RecipientMode)
	require.Equal(testingT, []string{testTrafficReportTeamEmail}, stored.SelectedRecipientEmails())
}

func TestSaveTrafficReportScheduleRejectsUnknownSelectedRecipient(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	payload := trafficReportScheduleRequest{
		Enabled:         true,
		Frequency:       model.TrafficReportFrequencyDaily,
		RecipientMode:   model.TrafficReportRecipientModeSelected,
		RecipientEmails: []string{testTrafficReportOtherEmail},
		Timezone:        model.DefaultTrafficReportTimezone,
	}
	context, recorder := buildTrafficReportContext(http.MethodPut, testTrafficReportPath, marshalTrafficReportSchedule(testingT, payload))
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SaveSchedule(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
	require.Contains(testingT, recorder.Body.String(), errorValueInvalidTrafficReportSchedule)
}

func TestSaveTrafficReportScheduleResetsRetryState(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	previousSentAt := time.Date(2026, time.April, 20, 9, 0, 0, 0, time.UTC)
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyDaily,
		RecipientEmail: "bad-recipient@example.com",
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       9,
		SendMinute:     0,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
		ReferenceTime:  previousSentAt,
	})
	require.NoError(testingT, scheduleErr)
	schedule.RetryCount = defaultTrafficReportSchedulerRetries
	schedule.LastStatus = model.TrafficReportStatusFailed
	schedule.LastError = trafficReportStatusDispatchFailed
	schedule.LastAttemptedAt = time.Date(2026, time.April, 23, 15, 30, 0, 0, time.UTC)
	schedule.LastSentAt = previousSentAt
	schedule.ProviderMessageID = "pinguin-old-message"
	require.NoError(testingT, harness.database.Create(&schedule).Error)

	hour := 16
	minute := 30
	payload := trafficReportScheduleRequest{
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyDaily,
		RecipientEmail: testTrafficReportRecipient,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       &hour,
		SendMinute:     &minute,
	}
	context, recorder := buildTrafficReportContext(http.MethodPut, testTrafficReportPath, marshalTrafficReportSchedule(testingT, payload))
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SaveSchedule(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	response := decodeTrafficReportSchedule(testingT, recorder)
	require.Equal(testingT, model.TrafficReportStatusPending, response.LastStatus)
	require.Empty(testingT, response.LastError)
	require.Equal(testingT, previousSentAt.Unix(), response.LastSentAt)

	var stored model.TrafficReportSchedule
	require.NoError(testingT, harness.database.First(&stored, "site_id = ?", testTrafficReportSiteID).Error)
	require.Equal(testingT, schedule.ID, stored.ID)
	require.Equal(testingT, testTrafficReportOwnerEmail, stored.RecipientEmail)
	require.Equal(testingT, 0, stored.RetryCount)
	require.Equal(testingT, model.TrafficReportStatusPending, stored.LastStatus)
	require.Empty(testingT, stored.LastError)
	require.True(testingT, stored.LastAttemptedAt.IsZero())
	require.Empty(testingT, stored.ProviderMessageID)
	require.WithinDuration(testingT, previousSentAt, stored.LastSentAt, time.Second)

	repository := trafficReportRepository{database: harness.database}
	jobs, pendingErr := repository.PendingJobs(context.Request.Context(), defaultTrafficReportSchedulerRetries, stored.NextSendAt.Add(time.Second))
	require.NoError(testingT, pendingErr)
	require.Len(testingT, jobs, 1)
	require.Equal(testingT, schedule.ID, jobs[0].ID)
}

func TestSaveTrafficReportScheduleRejectsInvalidValues(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	hour := 9
	payload := trafficReportScheduleRequest{
		Enabled:        true,
		Frequency:      "hourly",
		RecipientEmail: "not-an-email",
		Timezone:       "Mars/Olympus",
		SendHour:       &hour,
	}
	context, recorder := buildTrafficReportContext(http.MethodPut, testTrafficReportPath, marshalTrafficReportSchedule(testingT, payload))
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SaveSchedule(context)
	require.Equal(testingT, http.StatusBadRequest, recorder.Code)
	require.Contains(testingT, recorder.Body.String(), errorValueInvalidTrafficReportSchedule)
}

func TestSaveTrafficReportScheduleRejectsForbiddenUser(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	context, recorder := buildTrafficReportContext(http.MethodPut, testTrafficReportPath, []byte(`{}`))
	setTrafficReportUser(context, testTrafficReportOtherEmail)

	harness.handlers.SaveSchedule(context)
	require.Equal(testingT, http.StatusForbidden, recorder.Code)
}

func TestSendTrafficReportTestUsesPinguinSender(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyDaily,
		RecipientEmail: testTrafficReportRecipient,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       model.DefaultTrafficReportSendHour,
		SendMinute:     model.DefaultTrafficReportSendMinute,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
	})
	require.NoError(testingT, scheduleErr)
	require.NoError(testingT, harness.database.Create(&schedule).Error)
	context, recorder := buildTrafficReportContext(http.MethodPost, testTrafficReportTestPath, nil)
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SendTestReport(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	require.Len(testingT, harness.emailSender.calls, 1)
	call := harness.emailSender.calls[0]
	require.Equal(testingT, testTrafficReportRecipient, call.recipient)
	require.Contains(testingT, call.subject, "Daily traffic report")
	require.Contains(testingT, call.message, "Page views: 12")
	require.Contains(testingT, call.message, "/pricing: 6 views")
	require.Contains(testingT, call.message, "desktop: 8 visits")
}

func TestSendTrafficReportTestUsesAggregateTotalsForDailyWindow(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	harness.stats.trend = []DailyVisitTrendStat{
		{Date: time.Date(2026, time.April, 22, 0, 0, 0, 0, time.UTC), PageViews: 1, UniqueVisitors: 1},
		{Date: time.Date(2026, time.April, 23, 0, 0, 0, 0, time.UTC), PageViews: 1, UniqueVisitors: 1},
	}
	harness.stats.visitCount = 2
	harness.stats.uniqueVisitorCount = 1
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyDaily,
		RecipientEmail: testTrafficReportRecipient,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       model.DefaultTrafficReportSendHour,
		SendMinute:     model.DefaultTrafficReportSendMinute,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
	})
	require.NoError(testingT, scheduleErr)
	require.NoError(testingT, harness.database.Create(&schedule).Error)
	context, recorder := buildTrafficReportContext(http.MethodPost, testTrafficReportTestPath, nil)
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SendTestReport(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	require.Len(testingT, harness.emailSender.calls, 1)
	require.Equal(testingT, 1, harness.stats.visitCountDays)
	require.Equal(testingT, 1, harness.stats.uniqueVisitorCountDays)
	message := harness.emailSender.calls[0].message
	require.Contains(testingT, message, "Page views: 2")
	require.Contains(testingT, message, "Unique visitors: 1")
	require.NotContains(testingT, message, "Unique visitors: 2")
}

func TestSendTrafficReportTestSendsToWholeTeam(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	insertTrafficReportTeamMember(testingT, harness.database, testTrafficReportSecondTeamEmail)
	insertTrafficReportTeamMember(testingT, harness.database, testTrafficReportTeamEmail)
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyDaily,
		RecipientEmail: testTrafficReportOwnerEmail,
		RecipientMode:  model.TrafficReportRecipientModeTeam,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       model.DefaultTrafficReportSendHour,
		SendMinute:     model.DefaultTrafficReportSendMinute,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
	})
	require.NoError(testingT, scheduleErr)
	require.NoError(testingT, harness.database.Create(&schedule).Error)
	context, recorder := buildTrafficReportContext(http.MethodPost, testTrafficReportTestPath, nil)
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SendTestReport(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	var recipients []string
	for _, call := range harness.emailSender.calls {
		recipients = append(recipients, call.recipient)
	}
	require.ElementsMatch(testingT, []string{testTrafficReportOwnerEmail, testTrafficReportTeamEmail, testTrafficReportSecondTeamEmail}, recipients)
}

func TestSendTrafficReportTestSendsToSelectedTeamMembers(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	insertTrafficReportTeamMember(testingT, harness.database, testTrafficReportTeamEmail)
	insertTrafficReportTeamMember(testingT, harness.database, testTrafficReportSecondTeamEmail)
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:          testTrafficReportSiteID,
		Enabled:         true,
		Frequency:       model.TrafficReportFrequencyDaily,
		RecipientEmail:  testTrafficReportOwnerEmail,
		RecipientMode:   model.TrafficReportRecipientModeSelected,
		RecipientEmails: []string{testTrafficReportSecondTeamEmail},
		Timezone:        model.DefaultTrafficReportTimezone,
		SendHour:        model.DefaultTrafficReportSendHour,
		SendMinute:      model.DefaultTrafficReportSendMinute,
		Weekday:         model.DefaultTrafficReportWeekday,
		MonthDay:        model.DefaultTrafficReportMonthDay,
	})
	require.NoError(testingT, scheduleErr)
	require.NoError(testingT, harness.database.Create(&schedule).Error)
	context, recorder := buildTrafficReportContext(http.MethodPost, testTrafficReportTestPath, nil)
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SendTestReport(context)
	require.Equal(testingT, http.StatusOK, recorder.Code)
	require.Len(testingT, harness.emailSender.calls, 1)
	require.Equal(testingT, testTrafficReportSecondTeamEmail, harness.emailSender.calls[0].recipient)
}

func TestSendTrafficReportTestRequiresEmailEnabled(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, false)
	insertTrafficReportSite(testingT, harness.database)
	context, recorder := buildTrafficReportContext(http.MethodPost, testTrafficReportTestPath, nil)
	setTrafficReportUser(context, testTrafficReportOwnerEmail)

	harness.handlers.SendTestReport(context)
	require.Equal(testingT, http.StatusServiceUnavailable, recorder.Code)
	require.Empty(testingT, harness.emailSender.calls)
	require.Contains(testingT, recorder.Body.String(), errorValueTrafficReportEmailDisabled)
}

func TestBuildTrafficReportEmailRendersTemplateFallbackSections(testingT *testing.T) {
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyWeekly,
		RecipientEmail: testTrafficReportRecipient,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       model.DefaultTrafficReportSendHour,
		SendMinute:     model.DefaultTrafficReportSendMinute,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
	})
	require.NoError(testingT, scheduleErr)

	report, reportErr := buildTrafficReportEmail(context.Background(), &recordingTrafficReportStatsProvider{}, model.Site{
		ID:   testTrafficReportSiteID,
		Name: testTrafficReportSiteName,
	}, schedule)
	require.NoError(testingT, reportErr)
	require.Equal(testingT, "Weekly traffic report for "+testTrafficReportSiteName, report.subject)
	require.Contains(testingT, report.message, "Window: last 7 days")
	require.Contains(testingT, report.message, "Page views: 0")
	require.Contains(testingT, report.message, "- No page views recorded.")
	require.Contains(testingT, report.message, "- No device data recorded.")
	require.Contains(testingT, report.message, "- No location data recorded.")
}

func TestBuildTrafficReportEmailUsesReportWindowForBreakdowns(testingT *testing.T) {
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyMonthly,
		RecipientEmail: testTrafficReportRecipient,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       model.DefaultTrafficReportSendHour,
		SendMinute:     model.DefaultTrafficReportSendMinute,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
	})
	require.NoError(testingT, scheduleErr)
	stats := &recordingTrafficReportStatsProvider{
		topPages: []TopPageStat{{Path: "/monthly", VisitCount: 4}},
	}

	report, reportErr := buildTrafficReportEmail(context.Background(), stats, model.Site{
		ID:   testTrafficReportSiteID,
		Name: testTrafficReportSiteName,
	}, schedule)
	require.NoError(testingT, reportErr)
	require.Equal(testingT, 30, stats.visitCountDays)
	require.Equal(testingT, 30, stats.uniqueVisitorCountDays)
	require.Equal(testingT, 30, stats.topPagesDays)
	require.Equal(testingT, trafficReportTopPagesLimit, stats.topPagesLimit)
	require.Equal(testingT, 30, stats.deviceDays)
	require.Equal(testingT, trafficReportTopPagesLimit, stats.deviceLimit)
	require.Equal(testingT, 30, stats.locationDays)
	require.Equal(testingT, trafficReportTopPagesLimit, stats.locationLimit)
	require.Contains(testingT, report.message, "Window: last 30 days")
	require.Contains(testingT, report.message, "/monthly: 4 views")
}

func TestBuildTrafficReportEmailScopesDimensionsToReportWindow(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyWeekly,
		RecipientEmail: testTrafficReportRecipient,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       model.DefaultTrafficReportSendHour,
		SendMinute:     model.DefaultTrafficReportSendMinute,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
	})
	require.NoError(testingT, scheduleErr)

	today := time.Now().UTC().Truncate(24 * time.Hour)
	visits := []model.SiteVisitInput{
		{
			SiteID:    testTrafficReportSiteID,
			URL:       testTrafficReportAllowedOrigin + "/recent-mobile",
			VisitorID: "11111111-1111-1111-1111-111111111111",
			Viewport:  "390x844",
			Timezone:  "America/Los_Angeles",
			Occurred:  today.Add(2 * time.Hour),
		},
		{
			SiteID:    testTrafficReportSiteID,
			URL:       testTrafficReportAllowedOrigin + "/recent-desktop",
			VisitorID: "22222222-2222-2222-2222-222222222222",
			Viewport:  "1440x900",
			Timezone:  "America/New_York",
			Occurred:  today.Add(3 * time.Hour),
		},
		{
			SiteID:    testTrafficReportSiteID,
			URL:       testTrafficReportAllowedOrigin + "/old-tablet",
			VisitorID: "33333333-3333-3333-3333-333333333333",
			Viewport:  "800x600",
			Timezone:  "UTC",
			Occurred:  today.AddDate(0, 0, -8).Add(4 * time.Hour),
		},
	}
	for _, input := range visits {
		visit, visitErr := model.NewSiteVisit(input)
		require.NoError(testingT, visitErr)
		require.NoError(testingT, harness.database.Create(&visit).Error)
	}

	report, reportErr := buildTrafficReportEmail(context.Background(), NewDatabaseSiteStatisticsProvider(harness.database), model.Site{
		ID:   testTrafficReportSiteID,
		Name: testTrafficReportSiteName,
	}, schedule)
	require.NoError(testingT, reportErr)
	require.Contains(testingT, report.message, "Window: last 7 days")
	require.Contains(testingT, report.message, "Page views: 2")
	require.Contains(testingT, report.message, "Unique visitors: 2")
	require.Contains(testingT, report.message, "- /recent-desktop: 1 view")
	require.Contains(testingT, report.message, "- /recent-mobile: 1 view")
	require.NotContains(testingT, report.message, "old-tablet")
	require.Contains(testingT, report.message, "- desktop: 1 visit")
	require.Contains(testingT, report.message, "- mobile: 1 visit")
	require.NotContains(testingT, report.message, "tablet: 1 visit")
	require.Contains(testingT, report.message, "- Browser time zone (America/Los_Angeles): 1 page view, 1 unique visitor")
	require.Contains(testingT, report.message, "- Browser time zone (America/New_York): 1 page view, 1 unique visitor")
	require.NotContains(testingT, report.message, "Browser time zone (UTC)")
}

func TestTrafficIdentityIPGeolocationEmail(testingT *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "location-rollup.json"))
	require.NoError(testingT, err)
	var payload LocationDistributionResponse
	require.NoError(testingT, json.Unmarshal(fixture, &payload))
	site := model.Site{ID: testTrafficReportSiteID, Name: testTrafficReportSiteName}
	schedule := model.TrafficReportSchedule{Frequency: model.TrafficReportFrequencyDaily}
	const attribution = "IP geolocation by DB-IP (https://db-ip.com)"
	for _, scenario := range []struct {
		name      string
		locations []LocationDistributionStat
		want      string
	}{
		{"mixed area", []LocationDistributionStat{LocationDistributionStat(payload.Locations[0])}, "California, United States: 4 page views, 2 unique visitors (Trusted edge: 2, IP estimate: 2)"},
		{"IP estimate below the location limit", []LocationDistributionStat{{Label: "New York, United States", Source: locationSourceEdgeGeo, VisitCount: 7, UniqueVisitorCount: 2, SourceCounts: []LocationSourceCount{{Source: locationSourceEdgeGeo, VisitCount: 7}}}}, "New York, United States: 7 page views, 2 unique visitors (Trusted edge: 7)"},
	} {
		testingT.Run(scenario.name, func(testingT *testing.T) {
			stats := &recordingTrafficReportStatsProvider{locations: LocationReport{Locations: scenario.locations, UsesIPGeolocation: payload.UsesIPGeolocation}}
			report, err := buildTrafficReportEmail(context.Background(), stats, site, schedule)
			require.NoError(testingT, err)
			require.Contains(testingT, report.message, scenario.want)
			require.Equal(testingT, 1, strings.Count(report.message, attribution))
			require.NotContains(testingT, report.message, "confidence")
		})
	}
}

func TestTrafficReportSchedulerSendsDueSchedule(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyDaily,
		RecipientEmail: testTrafficReportRecipient,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       9,
		SendMinute:     0,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
		ReferenceTime:  time.Now().UTC().Add(-48 * time.Hour),
	})
	require.NoError(testingT, scheduleErr)
	schedule.NextSendAt = time.Now().UTC().Add(-time.Hour)
	require.NoError(testingT, harness.database.Create(&schedule).Error)

	trafficScheduler, schedulerErr := NewTrafficReportScheduler(harness.database, zap.NewNop(), harness.stats, harness.emailSender, time.Millisecond, 5)
	require.NoError(testingT, schedulerErr)
	trafficScheduler.RunOnce(context.Background())

	require.Len(testingT, harness.emailSender.calls, 1)
	var stored model.TrafficReportSchedule
	require.NoError(testingT, harness.database.First(&stored, "id = ?", schedule.ID).Error)
	require.Equal(testingT, model.TrafficReportStatusSent, stored.LastStatus)
	require.Equal(testingT, 0, stored.RetryCount)
	require.Empty(testingT, stored.LastError)
	require.False(testingT, stored.LastSentAt.IsZero())
	require.True(testingT, stored.NextSendAt.After(time.Now().UTC()))
}

func TestTrafficReportSchedulerRecordsSendFailure(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	harness.emailSender.err = errors.New("smtp failed")
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyDaily,
		RecipientEmail: testTrafficReportRecipient,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       9,
		SendMinute:     0,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
		ReferenceTime:  time.Now().UTC().Add(-48 * time.Hour),
	})
	require.NoError(testingT, scheduleErr)
	schedule.NextSendAt = time.Now().UTC().Add(-time.Hour)
	require.NoError(testingT, harness.database.Create(&schedule).Error)

	trafficScheduler, schedulerErr := NewTrafficReportScheduler(harness.database, zap.NewNop(), harness.stats, harness.emailSender, time.Millisecond, 5)
	require.NoError(testingT, schedulerErr)
	trafficScheduler.RunOnce(context.Background())

	require.Len(testingT, harness.emailSender.calls, 1)
	var stored model.TrafficReportSchedule
	require.NoError(testingT, harness.database.First(&stored, "id = ?", schedule.ID).Error)
	require.Equal(testingT, model.TrafficReportStatusFailed, stored.LastStatus)
	require.Equal(testingT, 1, stored.RetryCount)
	require.True(testingT, strings.Contains(stored.LastError, trafficReportStatusDispatchFailed))
	require.True(testingT, stored.LastSentAt.IsZero())
}

func TestTrafficReportSchedulerDoesNotRetryPartialTeamDelivery(testingT *testing.T) {
	harness := buildTrafficReportHarness(testingT, true)
	insertTrafficReportSite(testingT, harness.database)
	insertTrafficReportTeamMember(testingT, harness.database, testTrafficReportTeamEmail)
	insertTrafficReportTeamMember(testingT, harness.database, testTrafficReportSecondTeamEmail)
	harness.emailSender.errorsByRecipient = map[string]error{
		testTrafficReportSecondTeamEmail: errors.New("smtp failed"),
	}
	schedule, scheduleErr := model.NewTrafficReportSchedule(model.TrafficReportScheduleInput{
		SiteID:         testTrafficReportSiteID,
		Enabled:        true,
		Frequency:      model.TrafficReportFrequencyDaily,
		RecipientEmail: testTrafficReportOwnerEmail,
		RecipientMode:  model.TrafficReportRecipientModeTeam,
		Timezone:       model.DefaultTrafficReportTimezone,
		SendHour:       9,
		SendMinute:     0,
		Weekday:        model.DefaultTrafficReportWeekday,
		MonthDay:       model.DefaultTrafficReportMonthDay,
		ReferenceTime:  time.Now().UTC().Add(-48 * time.Hour),
	})
	require.NoError(testingT, scheduleErr)
	schedule.NextSendAt = time.Now().UTC().Add(-time.Hour)
	require.NoError(testingT, harness.database.Create(&schedule).Error)

	trafficScheduler, schedulerErr := NewTrafficReportScheduler(harness.database, zap.NewNop(), harness.stats, harness.emailSender, time.Millisecond, 5)
	require.NoError(testingT, schedulerErr)
	trafficScheduler.RunOnce(context.Background())

	require.Len(testingT, harness.emailSender.calls, 3)
	recipients := make([]string, 0, len(harness.emailSender.calls))
	for _, call := range harness.emailSender.calls {
		recipients = append(recipients, call.recipient)
	}
	require.ElementsMatch(testingT, []string{testTrafficReportOwnerEmail, testTrafficReportTeamEmail, testTrafficReportSecondTeamEmail}, recipients)
	var stored model.TrafficReportSchedule
	require.NoError(testingT, harness.database.First(&stored, "id = ?", schedule.ID).Error)
	require.Equal(testingT, model.TrafficReportStatusSent, stored.LastStatus)
	require.Equal(testingT, 0, stored.RetryCount)
	require.Empty(testingT, stored.LastError)
	require.False(testingT, stored.LastSentAt.IsZero())
	require.True(testingT, stored.NextSendAt.After(time.Now().UTC()))

	trafficScheduler.RunOnce(context.Background())
	require.Len(testingT, harness.emailSender.calls, 3)
}
