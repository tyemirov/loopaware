package api

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/MarkoPoloResearchLab/loopaware/internal/model"
	"github.com/MarkoPoloResearchLab/loopaware/internal/storage"
)

// Callbacks deliberately interleave operations at the network boundary. No
// sleeps or assumptions about goroutine scheduling are needed to reproduce the
// stale-snapshot races.
type siteHealthProbeFunc func(context.Context, string, time.Duration) SiteHealthProbeResult

func (probe siteHealthProbeFunc) Probe(ctx context.Context, targetURL string, timeout time.Duration) SiteHealthProbeResult {
	return probe(ctx, targetURL, timeout)
}

type siteHealthEmailFunc func(context.Context, string, string, string) error

func (send siteHealthEmailFunc) SendEmail(ctx context.Context, recipient, subject, message string) error {
	return send(ctx, recipient, subject, message)
}

func concurrencyMonitorRequest(enabled bool, targetURL string) siteHealthMonitorRequest {
	return siteHealthMonitorRequest{
		Enabled: enabled, TargetURL: targetURL,
		IntervalSeconds: siteHealthIntPointer(300), TimeoutSeconds: siteHealthIntPointer(5),
		FailureThreshold: siteHealthIntPointer(1), RecipientMode: model.SiteRecipientModeManager,
	}
}

func loadConcurrencyMonitor(testingT *testing.T, harness siteHealthHarness, siteID string) model.SiteHealthMonitor {
	testingT.Helper()
	var monitor model.SiteHealthMonitor
	require.NoError(testingT, harness.database.First(&monitor, "site_id = ?", siteID).Error)
	return monitor
}

func concurrencyEvents(testingT *testing.T, harness siteHealthHarness, siteID string) []model.SiteHealthEvent {
	testingT.Helper()
	var events []model.SiteHealthEvent
	require.NoError(testingT, harness.database.Where("site_id = ?", siteID).Find(&events).Error)
	return events
}

func concurrencyFailure(targetURL string, checkedAt time.Time) SiteHealthProbeResult {
	return SiteHealthProbeResult{
		TargetURL: targetURL, CheckedAt: checkedAt, StatusCode: http.StatusServiceUnavailable,
		ErrorCode: model.SiteHealthErrorHTTP5xx, ErrorMessage: "HTTP 503", Duration: time.Second,
	}
}

func TestSiteHealthConcurrentConfigurationDiscardsProbe(testingT *testing.T) {
	changedTarget := testSiteHealthAllowedOrigin + "/HEALTHZ"
	cases := []struct {
		name   string
		change func(*testing.T, siteHealthHarness)
	}{
		{"disable", func(testingT *testing.T, harness siteHealthHarness) {
			saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(false, testSiteHealthTargetURL))
		}},
		{"retarget_case_sensitive_path", func(testingT *testing.T, harness siteHealthHarness) {
			saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, changedTarget))
		}},
		{"target_aba", func(testingT *testing.T, harness siteHealthHarness) {
			saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, changedTarget))
			saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
		}},
		{"disable_enable", func(testingT *testing.T, harness siteHealthHarness) {
			saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(false, testSiteHealthTargetURL))
			saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
		}},
		{"settings_only", func(testingT *testing.T, harness siteHealthHarness) {
			request := concurrencyMonitorRequest(true, testSiteHealthTargetURL)
			request.IntervalSeconds = siteHealthIntPointer(600)
			request.TimeoutSeconds = siteHealthIntPointer(10)
			request.FailureThreshold = siteHealthIntPointer(3)
			request.RecipientMode = model.SiteRecipientModeSelected
			request.RecipientEmails = []string{testSiteHealthTeamEmail}
			saveSiteHealthMonitor(testingT, harness, request)
		}},
	}
	for _, manual := range []bool{false, true} {
		path := "scheduled"
		if manual {
			path = "manual"
		}
		for _, testCase := range cases {
			testingT.Run(path+"/"+testCase.name, func(testingT *testing.T) {
				harness := buildSiteHealthHarness(testingT, true, nil)
				insertSiteHealthSite(testingT, harness.database)
				insertSiteHealthTeamMember(testingT, harness.database, testSiteHealthTeamEmail)
				saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
				var saved model.SiteHealthMonitor
				probeCalls := 0
				harness.manager.prober = siteHealthProbeFunc(func(_ context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
					probeCalls++
					require.Equal(testingT, testSiteHealthTargetURL, targetURL)
					testCase.change(testingT, harness)
					saved = loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID)
					return concurrencyFailure(targetURL, harness.referenceAt.Add(time.Second))
				})
				if manual {
					requestContext, recorder := buildSiteHealthContext(http.MethodPost, testSiteHealthCheckPath, nil)
					setSiteHealthUser(requestContext, testSiteHealthOwnerEmail)
					harness.handlers.RunCheck(requestContext)
					require.Equal(testingT, http.StatusConflict, recorder.Code, recorder.Body.String())
				} else {
					harness.manager.RunDueChecks(context.Background())
				}
				require.Equal(testingT, 1, probeCalls)
				actual := loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID)
				require.Equal(testingT, saved, actual)
				require.Equal(testingT, model.SiteHealthStatusUnknown, actual.Status)
				require.True(testingT, actual.LastCheckedAt.IsZero())
				require.Empty(testingT, concurrencyEvents(testingT, harness, testSiteHealthSiteID))
				require.Empty(testingT, harness.emailSender.calls)
			})
		}
	}
}

func TestSiteHealthQueuedMonitorRechecksEligibility(testingT *testing.T) {
	for _, change := range []string{"disable", "retarget", "manual_check"} {
		testingT.Run(change, func(testingT *testing.T) {
			harness := buildSiteHealthHarness(testingT, true, nil)
			firstSite := insertSiteHealthSite(testingT, harness.database)
			saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
			firstMonitor := loadConcurrencyMonitor(testingT, harness, firstSite.ID)
			require.NoError(testingT, harness.database.Model(&model.SiteHealthMonitor{}).Where("id = ?", firstMonitor.ID).
				Update("next_check_at", harness.referenceAt.Add(-time.Minute)).Error)
			secondSite := model.Site{
				ID: storage.NewID(), Name: "Queued site", AllowedOrigin: "https://queued.example.com",
				OwnerEmail: testSiteHealthOwnerEmail, CreatorEmail: testSiteHealthOwnerEmail,
			}
			require.NoError(testingT, harness.database.Create(&secondSite).Error)
			secondMonitor, err := buildSiteHealthMonitorFromRequest(secondSite, testSiteHealthOwnerEmail,
				concurrencyMonitorRequest(true, secondSite.AllowedOrigin), harness.referenceAt)
			require.NoError(testingT, err)
			require.NoError(testingT, harness.database.Create(&secondMonitor).Error)

			var targets []string
			newTarget := secondSite.AllowedOrigin + "/new"
			harness.manager.prober = siteHealthProbeFunc(func(ctx context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
				targets = append(targets, targetURL)
				if targetURL == firstMonitor.TargetURL {
					switch change {
					case "manual_check":
						_, err := harness.manager.RunManualCheck(ctx, secondSite, secondMonitor)
						require.NoError(testingT, err)
					default:
						request := concurrencyMonitorRequest(change != "disable", secondMonitor.TargetURL)
						if change == "retarget" {
							request.TargetURL = newTarget
						}
						updated, err := buildSiteHealthMonitorFromRequest(secondSite, testSiteHealthOwnerEmail, request, harness.referenceAt)
						require.NoError(testingT, err)
						_, err = harness.handlers.upsertMonitor(ctx, updated)
						require.NoError(testingT, err)
					}
				}
				return SiteHealthProbeResult{TargetURL: targetURL, Success: true, StatusCode: http.StatusNoContent, CheckedAt: harness.referenceAt}
			})
			harness.manager.RunDueChecks(context.Background())
			actual := loadConcurrencyMonitor(testingT, harness, secondSite.ID)
			switch change {
			case "disable":
				require.Equal(testingT, []string{firstMonitor.TargetURL}, targets)
				require.False(testingT, actual.Enabled)
				require.True(testingT, actual.LastCheckedAt.IsZero())
			case "retarget":
				require.Equal(testingT, []string{firstMonitor.TargetURL, newTarget}, targets)
				require.Equal(testingT, newTarget, actual.TargetURL)
				require.Equal(testingT, model.SiteHealthStatusUp, actual.Status)
			case "manual_check":
				require.Equal(testingT, []string{firstMonitor.TargetURL, secondMonitor.TargetURL}, targets)
				require.Equal(testingT, model.SiteHealthStatusUp, actual.Status)
			}
		})
	}
}

func TestSiteHealthSettingsWritePreservesInterveningCheckState(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	insertSiteHealthSite(testingT, harness.database)
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
	original := loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID)
	checkedAt := harness.referenceAt.Add(time.Second)
	injected := false
	// Simulate a check that has updated the row just before settings SQL runs.
	// The old read-then-Save path replaces these fields with its stale copy.
	inject := func(database *gorm.DB) {
		if injected || database.Statement.Schema == nil || database.Statement.Schema.Table != "site_health_monitors" {
			return
		}
		injected = true
		write := database.Session(&gorm.Session{NewDB: true}).Model(&model.SiteHealthMonitor{}).
			Where("id = ?", original.ID).UpdateColumns(map[string]any{
			"status": model.SiteHealthStatusDown, "consecutive_failures": 2,
			"last_checked_at": checkedAt, "last_failure_at": checkedAt,
			"last_status_code": http.StatusServiceUnavailable, "last_error_code": model.SiteHealthErrorHTTP5xx,
			"last_error_message": "HTTP 503", "last_duration_ms": 1000,
			"last_alerted_status": model.SiteHealthStatusDown, "last_alerted_at": checkedAt,
		})
		require.NoError(testingT, write.Error)
		require.EqualValues(testingT, 1, write.RowsAffected)
	}
	const callback = "test:intervening_site_health_state"
	require.NoError(testingT, harness.database.Callback().Create().Before("gorm:create").Register(callback, inject))
	require.NoError(testingT, harness.database.Callback().Update().Before("gorm:update").Register(callback, inject))
	testingT.Cleanup(func() {
		_ = harness.database.Callback().Create().Remove(callback)
		_ = harness.database.Callback().Update().Remove(callback)
	})
	request := concurrencyMonitorRequest(false, testSiteHealthTargetURL)
	request.IntervalSeconds = siteHealthIntPointer(600)
	response := saveSiteHealthMonitor(testingT, harness, request)
	require.True(testingT, injected)
	require.False(testingT, response.Enabled)
	require.Equal(testingT, model.SiteHealthStatusDown, response.Status)
	require.Equal(testingT, 2, response.ConsecutiveFailures)
	require.Equal(testingT, checkedAt.Unix(), response.LastCheckedAt)
	actual := loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID)
	require.Equal(testingT, original.ID, actual.ID)
	require.Equal(testingT, 600, actual.IntervalSeconds)
	require.True(testingT, actual.NextCheckAt.IsZero())
	require.Equal(testingT, model.SiteHealthStatusDown, actual.LastAlertedStatus)
	require.True(testingT, checkedAt.Equal(actual.LastAlertedAt))

	// Even a case-only path change must reset every prior-target state field.
	retarget := saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthAllowedOrigin+"/HEALTHZ"))
	require.Equal(testingT, model.SiteHealthStatusUnknown, retarget.Status)
	actual = loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID)
	require.Equal(testingT, original.ID, actual.ID)
	require.Zero(testingT, actual.ConsecutiveFailures)
	require.True(testingT, actual.LastCheckedAt.IsZero())
	require.True(testingT, actual.LastSuccessAt.IsZero())
	require.True(testingT, actual.LastFailureAt.IsZero())
	require.Zero(testingT, actual.LastStatusCode)
	require.Empty(testingT, actual.LastErrorCode)
	require.Empty(testingT, actual.LastErrorMessage)
	require.Zero(testingT, actual.LastDurationMs)
	require.Empty(testingT, actual.LastAlertedStatus)
	require.True(testingT, actual.LastAlertedAt.IsZero())
}

func TestSiteHealthManualAndScheduledChecksShareGuard(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	insertSiteHealthSite(testingT, harness.database)
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
	calls := 0
	harness.manager.prober = siteHealthProbeFunc(func(_ context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
		calls++
		if calls == 1 {
			requestContext, recorder := buildSiteHealthContext(http.MethodPost, testSiteHealthCheckPath, nil)
			setSiteHealthUser(requestContext, testSiteHealthOwnerEmail)
			harness.handlers.RunCheck(requestContext)
			require.Equal(testingT, http.StatusConflict, recorder.Code, recorder.Body.String())
		}
		return concurrencyFailure(targetURL, harness.referenceAt)
	})
	harness.manager.RunDueChecks(context.Background())
	require.Equal(testingT, 1, calls)
	require.Equal(testingT, 1, loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID).ConsecutiveFailures)
	require.Len(testingT, concurrencyEvents(testingT, harness, testSiteHealthSiteID), 1)
	require.Len(testingT, harness.emailSender.calls, 1)
	// A subsequent manual request is accepted after the guard is released.
	runSiteHealthManualCheck(testingT, harness)
	require.Equal(testingT, 2, calls)
}

func TestSiteHealthConcurrentManagersRejectOlderResult(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	site := insertSiteHealthSite(testingT, harness.database)
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
	original := loadConcurrencyMonitor(testingT, harness, site.ID)
	// Separate managers intentionally have separate inFlight maps; only the
	// database timestamp and lifecycle predicates prevent a lost update or duplicate transition.
	otherManager := NewSiteHealthManager(harness.database, zap.NewNop(), siteHealthProbeFunc(func(_ context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
		return concurrencyFailure(targetURL, harness.referenceAt)
	}), harness.emailSender, true)
	harness.manager.prober = siteHealthProbeFunc(func(ctx context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
		_, err := otherManager.RunManualCheck(ctx, site, original)
		require.NoError(testingT, err)
		return SiteHealthProbeResult{TargetURL: targetURL, Success: true, StatusCode: http.StatusNoContent, CheckedAt: harness.referenceAt}
	})
	_, err := harness.manager.RunManualCheck(context.Background(), site, original)
	require.Error(testingT, err)
	actual := loadConcurrencyMonitor(testingT, harness, site.ID)
	require.Equal(testingT, model.SiteHealthStatusDown, actual.Status)
	require.Equal(testingT, 1, actual.ConsecutiveFailures)
	require.Equal(testingT, model.SiteHealthStatusDown, actual.LastAlertedStatus)
	require.Len(testingT, concurrencyEvents(testingT, harness, site.ID), 1)
	require.Len(testingT, harness.emailSender.calls, 1)
}

func TestSiteHealthDeletedMonitorIsNotRecreatedByProbe(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	site := insertSiteHealthSite(testingT, harness.database)
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
	original := loadConcurrencyMonitor(testingT, harness, site.ID)
	harness.manager.prober = siteHealthProbeFunc(func(_ context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
		require.NoError(testingT, harness.database.Delete(&original).Error)
		return concurrencyFailure(targetURL, harness.referenceAt)
	})
	harness.manager.RunDueChecks(context.Background())
	var count int64
	require.NoError(testingT, harness.database.Model(&model.SiteHealthMonitor{}).Where("site_id = ?", site.ID).Count(&count).Error)
	require.Zero(testingT, count)
	require.Empty(testingT, concurrencyEvents(testingT, harness, site.ID))
	require.Empty(testingT, harness.emailSender.calls)
}

func TestSiteHealthFirstManualCheckDoesNotReplaceNewSettings(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	insertSiteHealthSite(testingT, harness.database)
	newTarget := testSiteHealthAllowedOrigin + "/new"
	harness.manager.prober = siteHealthProbeFunc(func(_ context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
		saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, newTarget))
		return concurrencyFailure(targetURL, harness.referenceAt)
	})
	requestContext, recorder := buildSiteHealthContext(http.MethodPost, testSiteHealthCheckPath, nil)
	setSiteHealthUser(requestContext, testSiteHealthOwnerEmail)
	harness.handlers.RunCheck(requestContext)
	require.Equal(testingT, http.StatusConflict, recorder.Code, recorder.Body.String())
	actual := loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID)
	require.True(testingT, actual.Enabled)
	require.Equal(testingT, newTarget, actual.TargetURL)
	require.True(testingT, actual.LastCheckedAt.IsZero())
	require.Empty(testingT, concurrencyEvents(testingT, harness, testSiteHealthSiteID))
	require.Empty(testingT, harness.emailSender.calls)
}

func TestSiteHealthDisabledManualCheckStillPersistsWithoutAlert(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	insertSiteHealthSite(testingT, harness.database)
	harness.manager.prober = siteHealthProbeFunc(func(_ context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
		return SiteHealthProbeResult{TargetURL: targetURL, Success: true, StatusCode: http.StatusNoContent, CheckedAt: harness.referenceAt}
	})
	response := runSiteHealthManualCheck(testingT, harness)
	require.True(testingT, response.Persisted)
	require.False(testingT, response.Enabled)
	require.Equal(testingT, model.SiteHealthStatusUp, response.Status)
	require.Zero(testingT, response.NextCheckAt)
	require.Empty(testingT, harness.emailSender.calls)
}

func TestSiteHealthAlertSupersededDuringDelivery(testingT *testing.T) {
	for _, recipients := range []int{1, 2} {
		name := "single_recipient_ack"
		if recipients == 2 {
			name = "stop_remaining_recipients"
		}
		testingT.Run(name, func(testingT *testing.T) {
			harness := buildSiteHealthHarness(testingT, true, nil)
			insertSiteHealthSite(testingT, harness.database)
			insertSiteHealthTeamMember(testingT, harness.database, testSiteHealthTeamEmail)
			insertSiteHealthTeamMember(testingT, harness.database, testSiteHealthSecondTeamEmail)
			request := concurrencyMonitorRequest(true, testSiteHealthTargetURL)
			request.RecipientMode = model.SiteRecipientModeSelected
			request.RecipientEmails = []string{testSiteHealthTeamEmail, testSiteHealthSecondTeamEmail}[:recipients]
			saveSiteHealthMonitor(testingT, harness, request)
			harness.manager.prober = siteHealthProbeFunc(func(_ context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
				return concurrencyFailure(targetURL, harness.referenceAt)
			})
			newTarget := testSiteHealthAllowedOrigin + "/new"
			sendCalls := 0
			harness.manager.emailSender = siteHealthEmailFunc(func(_ context.Context, _, _, _ string) error {
				sendCalls++
				if sendCalls == 1 {
					saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, newTarget))
				}
				return nil
			})
			requestContext, recorder := buildSiteHealthContext(http.MethodPost, testSiteHealthCheckPath, nil)
			setSiteHealthUser(requestContext, testSiteHealthOwnerEmail)
			harness.handlers.RunCheck(requestContext)
			require.Equal(testingT, http.StatusConflict, recorder.Code, recorder.Body.String())
			require.Equal(testingT, 1, sendCalls)
			actual := loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID)
			require.Equal(testingT, newTarget, actual.TargetURL)
			require.Equal(testingT, model.SiteHealthStatusUnknown, actual.Status)
			require.Empty(testingT, actual.LastAlertedStatus)
			require.True(testingT, actual.LastAlertedAt.IsZero())
			// The original transition was valid when committed, and is retained as history.
			events := concurrencyEvents(testingT, harness, testSiteHealthSiteID)
			require.Len(testingT, events, 1)
			require.Equal(testingT, testSiteHealthTargetURL, events[0].TargetURL)
		})
	}
}

func TestSiteHealthAlertChecksCurrentMonitorBeforeDelivery(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	site := insertSiteHealthSite(testingT, harness.database)
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
	original := loadConcurrencyMonitor(testingT, harness, site.ID)
	result := concurrencyFailure(original.TargetURL, harness.referenceAt)
	updated, eventKind := applySiteHealthProbeResult(original, result)
	committed, persistErr := harness.manager.persistCheckResult(context.Background(), updated, result, eventKind)
	require.NoError(testingT, persistErr)
	require.Equal(testingT, loadConcurrencyMonitor(testingT, harness, site.ID), committed)
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(false, original.TargetURL))
	_, err := harness.manager.sendTransitionAlert(context.Background(), site, committed, result, eventKind)
	require.Error(testingT, err)
	require.Empty(testingT, harness.emailSender.calls)
	actual := loadConcurrencyMonitor(testingT, harness, site.ID)
	require.False(testingT, actual.Enabled)
	require.Empty(testingT, actual.LastAlertedStatus)
}

func TestSiteHealthTransitionRollsBackWhenEventInsertFails(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	insertSiteHealthSite(testingT, harness.database)
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
	original := loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID)
	const callback = "test:fail_site_health_event_insert"
	require.NoError(testingT, harness.database.Callback().Create().Before("gorm:create").Register(callback, func(database *gorm.DB) {
		if database.Statement.Schema != nil && database.Statement.Schema.Table == "site_health_events" {
			_ = database.AddError(errors.New("injected event insert failure"))
		}
	}))
	testingT.Cleanup(func() { _ = harness.database.Callback().Create().Remove(callback) })
	harness.manager.prober = siteHealthProbeFunc(func(_ context.Context, targetURL string, _ time.Duration) SiteHealthProbeResult {
		return concurrencyFailure(targetURL, harness.referenceAt)
	})
	requestContext, recorder := buildSiteHealthContext(http.MethodPost, testSiteHealthCheckPath, nil)
	setSiteHealthUser(requestContext, testSiteHealthOwnerEmail)
	harness.handlers.RunCheck(requestContext)
	require.Equal(testingT, http.StatusBadGateway, recorder.Code)
	require.Equal(testingT, original, loadConcurrencyMonitor(testingT, harness, testSiteHealthSiteID))
	require.Empty(testingT, concurrencyEvents(testingT, harness, testSiteHealthSiteID))
	require.Empty(testingT, harness.emailSender.calls)
}

func TestSiteHealthExistingTimestampDistinguishesChangesWithinOneSecond(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	site := insertSiteHealthSite(testingT, harness.database)
	writtenAt := harness.referenceAt
	harness.database.Config.NowFunc = func() time.Time { return writtenAt }
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
	original := loadConcurrencyMonitor(testingT, harness, site.ID)
	require.True(testingT, writtenAt.Equal(original.UpdatedAt))

	// A settings edit that restores the original configuration is still
	// distinguishable at the full precision of the existing timestamp.
	writtenAt = writtenAt.Add(time.Nanosecond)
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(false, original.TargetURL))
	writtenAt = writtenAt.Add(time.Nanosecond)
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, original.TargetURL))
	current := loadConcurrencyMonitor(testingT, harness, site.ID)
	require.True(testingT, writtenAt.Equal(current.UpdatedAt))
	require.Equal(testingT, original.UpdatedAt.Unix(), current.UpdatedAt.Unix())
	require.True(testingT, current.UpdatedAt.After(original.UpdatedAt))

	result := concurrencyFailure(original.TargetURL, harness.referenceAt)
	stale, eventKind := applySiteHealthProbeResult(original, result)
	writtenAt = writtenAt.Add(time.Nanosecond)
	_, persistErr := harness.manager.persistCheckResult(context.Background(), stale, result, eventKind)
	require.ErrorIs(testingT, persistErr, errSiteHealthCheckConflict)
	require.Equal(testingT, current, loadConcurrencyMonitor(testingT, harness, site.ID))
	require.Empty(testingT, concurrencyEvents(testingT, harness, site.ID))

	// The check's own completion timestamp can be the same second (or even
	// the same instant) as a previous check. UpdatedAt is the actual write time.
	updated, eventKind := applySiteHealthProbeResult(current, result)
	committed, persistErr := harness.manager.persistCheckResult(context.Background(), updated, result, eventKind)
	require.NoError(testingT, persistErr)
	require.True(testingT, writtenAt.Equal(committed.UpdatedAt))
	require.Equal(testingT, model.SiteHealthStatusDown, committed.Status)
	require.Len(testingT, concurrencyEvents(testingT, harness, site.ID), 1)
}

func TestSiteHealthTimestampCollisionDoesNotCommitAmbiguousWrite(testingT *testing.T) {
	harness := buildSiteHealthHarness(testingT, true, nil)
	site := insertSiteHealthSite(testingT, harness.database)
	harness.database.Config.NowFunc = func() time.Time { return harness.referenceAt }
	saveSiteHealthMonitor(testingT, harness, concurrencyMonitorRequest(true, testSiteHealthTargetURL))
	original := loadConcurrencyMonitor(testingT, harness, site.ID)

	settings, buildErr := buildSiteHealthMonitorFromRequest(site, testSiteHealthOwnerEmail,
		concurrencyMonitorRequest(false, original.TargetURL), harness.referenceAt)
	require.NoError(testingT, buildErr)
	_, saveErr := harness.handlers.upsertMonitor(context.Background(), settings)
	require.Error(testingT, saveErr)

	result := concurrencyFailure(original.TargetURL, harness.referenceAt)
	updated, eventKind := applySiteHealthProbeResult(original, result)
	_, persistErr := harness.manager.persistCheckResult(context.Background(), updated, result, eventKind)
	require.ErrorIs(testingT, persistErr, errSiteHealthCheckConflict)
	require.Equal(testingT, original, loadConcurrencyMonitor(testingT, harness, site.ID))
	require.Empty(testingT, concurrencyEvents(testingT, harness, site.ID))
	require.Empty(testingT, harness.emailSender.calls)
}
