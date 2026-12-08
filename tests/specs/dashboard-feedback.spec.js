// @ts-check
import { test, expect } from '@playwright/test';
import { resolveTestConfig } from '../helpers/config.js';
import { buildSessionCookie } from '../helpers/auth.js';
import { buildAdminUser, buildUniqueEmail, buildUniqueName, buildUniqueOrigin, createTestSite, openDashboard, selectSite } from '../helpers/fixtures.js';
import { apiRequest, createMobileApp, createMobileFeedback, createWidgetTestFeedback } from '../helpers/api.js';

const config = resolveTestConfig();
const adminUser = buildAdminUser(config);

function buildAdminCookie() {
  return buildSessionCookie(config, adminUser);
}

async function createFeedbackSite() {
  return createTestSite(config, buildAdminCookie(), {
    name: buildUniqueName('Feedback Site'),
    allowedOrigin: buildUniqueOrigin('feedback'),
    ownerEmail: config.adminEmail
  });
}

async function createDashboardFeedback(site, payload) {
  return createWidgetTestFeedback(config, buildAdminCookie(), site, payload);
}

async function openFeedbackSite(page, site) {
  await openDashboard(page, config, adminUser);
  await selectSite(page, site.id);
  await page.getByRole('tab', { name: 'Feedback', exact: true }).click();
  await expect(page.locator('[data-dashboard-card="feedback"]')).toBeVisible();
}

let publicFeedbackClientIPCounter = 1;
async function createPublicFeedback(site, payload) {
  const clientIP = `10.6.0.${publicFeedbackClientIPCounter}`;
  publicFeedbackClientIPCounter += 1;
  const { response, payload: body } = await apiRequest({
    baseURL: config.baseURL,
    path: '/public/feedback',
    method: 'POST',
    origin: site.allowed_origin,
    clientIP,
    body: {
      site_id: site.id,
      contact: payload.contact,
      message: payload.message,
      sentiment: payload.sentiment || '',
      source_url: payload.sourceUrl || ''
    }
  });
  if (!response.ok) {
    throw new Error(`create_public_feedback_failed:${response.status}:${JSON.stringify(body)}`);
  }
  return body;
}

test('feedback table prompts for site selection', async ({ page }) => {
  await openDashboard(page, config, adminUser, { allowEmptySites: true });
  await page.locator('#new-site-button').click();
  await page.getByRole('tab', { name: 'Feedback', exact: true }).click();
  await expect(page.locator('#feedback-table-body')).toContainText('Select a site to see details');
});

test('feedback table shows empty state after selection', async ({ page }) => {
  const site = await createFeedbackSite();
  await openFeedbackSite(page, site);
  await expect(page.locator('#edit-site-name')).toHaveValue(site.name);
  await expect(page.locator('#feedback-table-body')).toContainText('No feedback yet');
});

test('feedback table lists messages', async ({ page }) => {
  const site = await createFeedbackSite();
  await createDashboardFeedback(site, { contact: 'alpha@example.com', message: 'Alpha feedback' });
  await createDashboardFeedback(site, { contact: 'beta@example.com', message: 'Beta feedback' });
  await openFeedbackSite(page, site);
  await expect(page.locator('#edit-site-name')).toHaveValue(site.name);
  await expect(page.locator('#feedback-table-body')).toContainText('Alpha feedback');
  await expect(page.locator('#feedback-table-body')).toContainText('Beta feedback');
});

test('feedback table lists sentiment for sentiment-only feedback', async ({ page }) => {
  const site = await createFeedbackSite();
  await createDashboardFeedback(site, { contact: 'alpha@example.com', message: '', sentiment: 'happy' });
  await openFeedbackSite(page, site);
  await expect(page.locator('#edit-site-name')).toHaveValue(site.name);
  await expect(page.locator('#feedback-table-body')).toContainText('Happy');
  await expect(page.locator('#feedback-table-body')).toContainText('🙂');
});

test('feedback table shows mobile screen context', async ({ page }) => {
  const site = await createFeedbackSite();
  const mobileApp = await createMobileApp(config, buildAdminCookie(), site, {
    platform: 'android',
    appIdentifier: 'com.example.loopaware',
    displayName: 'LoopAware Android'
  });
  await createMobileFeedback(config, site, mobileApp, {
    contact: 'android@example.com',
    message: 'Payment form is unclear',
    sentiment: 'neutral',
    screen: {
      name: 'Checkout',
      path: '/checkout/payment'
    },
    app: {
      platform: 'android',
      application_id: 'com.example.loopaware',
      version: '2.4.0',
      build: '92',
      environment: 'production'
    },
    context: {
      plan: 'team',
      step: 'payment'
    }
  });
  await openFeedbackSite(page, site);
  await expect(page.locator('#edit-site-name')).toHaveValue(site.name);
  await expect(page.locator('#feedback-table-body')).toContainText('Payment form is unclear');
  await expect(page.locator('#feedback-table-body')).toContainText('Mobile · Android · Checkout');
  await expect(page.locator('#feedback-table-body')).toContainText('com.example.loopaware · v2.4.0 · build 92 · production');
  await expect(page.locator('#feedback-table-body')).toContainText('Context: plan=team, step=payment');
});

test('feedback table shows and searches web source pages', async ({ page }) => {
  const site = await createFeedbackSite();
  const sourceURL = `${site.allowed_origin}/checkout/payment?step=card`;
  await createPublicFeedback(site, {
    contact: buildUniqueEmail('source-page'),
    message: 'The card form is confusing',
    sourceUrl: sourceURL
  });
  await openFeedbackSite(page, site);
  await expect(page.locator('#edit-site-name')).toHaveValue(site.name);
  await expect(page.locator('#feedback-table-body')).toContainText('The card form is confusing');
  await expect(page.locator('#feedback-table-body')).toContainText(`Page: ${sourceURL}`);
  await page.locator('#messages-search-toggle-button').click();
  await page.locator('#messages-search-input').fill('step=card');
  await expect(page.locator('#feedback-table-body')).toContainText(`Page: ${sourceURL}`);
});

test('feedback count badge reflects totals', async ({ page }) => {
  const site = await createFeedbackSite();
  await createDashboardFeedback(site, { contact: 'one@example.com', message: 'One' });
  await createDashboardFeedback(site, { contact: 'two@example.com', message: 'Two' });
  await createDashboardFeedback(site, { contact: 'three@example.com', message: 'Three' });
  await openFeedbackSite(page, site);
  await expect(page.locator('#edit-site-name')).toHaveValue(site.name);
  await expect(page.locator('#feedback-count')).toContainText('3');
});

test('feedback search filters messages', async ({ page }) => {
  const site = await createFeedbackSite();
  await createDashboardFeedback(site, { contact: 'alpha@example.com', message: 'Alpha search' });
  await createDashboardFeedback(site, { contact: 'beta@example.com', message: 'Beta search' });
  await openFeedbackSite(page, site);
  await expect(page.locator('#edit-site-name')).toHaveValue(site.name);
  await expect(page.locator('#feedback-table-body')).toContainText('Alpha search');
  await expect(page.locator('#feedback-table-body')).toContainText('Beta search');
  await page.locator('#messages-search-toggle-button').click();
  await page.locator('#messages-search-input').fill('Alpha');
  await expect(page.locator('#feedback-table-body')).toContainText('Alpha search');
  await expect(page.locator('#feedback-table-body')).not.toContainText('Beta search');
});

test('feedback search filters by sentiment label', async ({ page }) => {
  const site = await createFeedbackSite();
  await createDashboardFeedback(site, { contact: 'happy@example.com', message: '', sentiment: 'happy' });
  await createDashboardFeedback(site, { contact: 'sad@example.com', message: '', sentiment: 'sad' });
  await openFeedbackSite(page, site);
  await expect(page.locator('#feedback-table-body')).toContainText('Happy');
  await expect(page.locator('#feedback-table-body')).toContainText('Sad');
  await page.locator('#messages-search-toggle-button').click();
  await page.locator('#messages-search-input').fill('happy');
  await expect(page.locator('#feedback-table-body')).toContainText('Happy');
  await expect(page.locator('#feedback-table-body')).not.toContainText('Sad');
});

test('feedback search shows empty state', async ({ page }) => {
  const site = await createFeedbackSite();
  await createDashboardFeedback(site, { contact: 'alpha@example.com', message: 'Alpha search' });
  await openFeedbackSite(page, site);
  await expect(page.locator('#edit-site-name')).toHaveValue(site.name);
  await expect(page.locator('#feedback-table-body')).toContainText('Alpha search');
  await page.locator('#messages-search-toggle-button').click();
  await page.locator('#messages-search-input').fill('NoMatch');
  await expect(page.locator('#feedback-table-body')).toContainText('No feedback matches your search');
});

test('new feedback appears without a refresh control', async ({ page }) => {
  const site = await createFeedbackSite();
  await createDashboardFeedback(site, { contact: 'first-live@example.com', message: 'First live message' });
  const feedbackStreamConnected = page.waitForResponse((response) => response.url().includes('/api/sites/feedback/events'));
  await openFeedbackSite(page, site);
  await feedbackStreamConnected;
  const feedbackCard = page.locator('[data-dashboard-card="feedback"]');
  await expect(page.locator('#feedback-table-body')).toContainText('First live message');
  await expect(feedbackCard.getByRole('button', { name: /refresh/i })).toHaveCount(0);

  await createDashboardFeedback(site, { contact: 'second-live@example.com', message: 'Second live message' });
  await expect(page.locator('#feedback-table-body')).toContainText('Second live message');
  await expect(page.locator('#feedback-table-body')).toContainText('First live message');
});

test('feedback created during an event stream outage appears after reconnection', async ({ page }) => {
  test.setTimeout(60000);
  const site = await createFeedbackSite();
  await createDashboardFeedback(site, { contact: 'before-outage@example.com', message: 'Before outage' });
  let releaseOutage = () => {};
  const outageReleased = new Promise((resolve) => { releaseOutage = () => resolve(undefined); });
  let streamRequests = 0;
  await page.route('**/api/sites/feedback/events', async (route) => {
    streamRequests += 1;
    if (streamRequests === 1) {
      await outageReleased;
      await route.abort();
      return;
    }
    await route.continue();
  });
  await openFeedbackSite(page, site);
  await expect(page.locator('#feedback-table-body')).toContainText('Before outage');

  await createDashboardFeedback(site, { contact: 'during-outage@example.com', message: 'During outage' });
  const streamReconnected = page.waitForResponse((response) => response.url().includes('/api/sites/feedback/events'));
  releaseOutage();
  await streamReconnected;
  await expect(page.locator('#feedback-table-body')).toContainText('During outage');
  await expect(page.locator('#feedback-table-body')).toContainText('Before outage');
});

test('feedback search toggle reveals input', async ({ page }) => {
  await openDashboard(page, config, adminUser);
  await page.getByRole('tab', { name: 'Feedback', exact: true }).click();
  await page.locator('#messages-search-toggle-button').click();
  await expect(page.locator('#messages-search-toggle-button')).toHaveAttribute('aria-expanded', 'true');
  await expect(page.locator('#messages-search-container')).toBeVisible();
});
