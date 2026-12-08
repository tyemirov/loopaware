// @ts-check
import { test, expect } from '@playwright/test';
import { resolveTestConfig } from '../helpers/config.js';
import { buildSessionCookie } from '../helpers/auth.js';
import { buildAdminUser, buildUniqueName, buildUniqueOrigin, createTestSite } from '../helpers/fixtures.js';
import { listSites, updateSite } from '../helpers/api.js';
import { applySessionCookie, parseRgb } from '../helpers/browser.js';
import { installExternalAssetStubs, waitForExternalAssetStubsToSettle } from '../helpers/externalAssets.js';

const config = resolveTestConfig();
const adminUser = buildAdminUser(config);

let site;

function buildAdminCookie() {
  return buildSessionCookie(config, adminUser);
}

test.beforeAll(async () => {
  site = await createTestSite(config, buildAdminCookie(), {
    name: buildUniqueName('Widget Test Page'),
    allowedOrigin: buildUniqueOrigin('widget-test-page'),
    ownerEmail: config.adminEmail
  });
});

async function readSite() {
  const payload = await listSites(config, buildAdminCookie());
  return Array.isArray(payload.sites) ? payload.sites.find((entry) => entry.id === site.id) : null;
}

async function openWidgetTestPage(page) {
  await installExternalAssetStubs(page, config);
  await applySessionCookie(page.context(), config, adminUser);
  await page.goto(`/app/widget-test?site_id=${encodeURIComponent(site.id)}`, { waitUntil: 'domcontentloaded' });
  await waitForExternalAssetStubsToSettle(page);
  await page.locator('#mp-feedback-bubble').waitFor();
}

function isSiteUpdate(request) {
  return request.url().includes(`/api/sites/${site.id}`) && request.method() === 'PATCH';
}

test('widget test page saves and previews feedback bubble accent color automatically', async ({ page }) => {
  await updateSite(config, buildAdminCookie(), site.id, {
    widget_accent_color: '#0d6efd'
  });
  await openWidgetTestPage(page);
  await expect(page.locator('#widget-test-accent-color')).toHaveValue('#0d6efd');
  await expect(page.locator('#widget-test-form').getByRole('button', { name: /save/i })).toHaveCount(0);

  const saveRequest = page.waitForRequest(isSiteUpdate);
  await page.locator('#widget-test-accent-color').fill('#ff5500');
  await expect(page.locator('#widget-test-summary-accent')).toHaveText('#ff5500');
  const bubbleColor = await page.locator('#mp-feedback-bubble').evaluate((element) => getComputedStyle(element).backgroundColor);
  expect(parseRgb(bubbleColor)).toEqual({ red: 255, green: 85, blue: 0 });

  const request = await saveRequest;
  expect(JSON.parse(request.postData() || '{}')).toMatchObject({
    widget_accent_color: '#ff5500'
  });
  await expect(page.locator('#widget-test-status')).toHaveText('Saved.');
  await expect(page).toHaveURL(/\/app\/widget-test\?site_id=/);
  await expect.poll(async () => {
    const refreshedSite = await readSite();
    return refreshedSite ? refreshedSite.widget_accent_color : '';
  }).toBe('#ff5500');
});

test('widget test page shows pending and failed automatic saves', async ({ page }) => {
  await updateSite(config, buildAdminCookie(), site.id, {
    widget_bubble_side: 'right',
    widget_bubble_bottom_offset: 16
  });
  await openWidgetTestPage(page);
  await expect(page.locator('#widget-test-bottom-offset')).toHaveValue('16');

  let releaseUpdate = () => {};
  const updateReleased = new Promise((resolve) => { releaseUpdate = () => resolve(undefined); });
  await page.route(`**/api/sites/${site.id}`, async (route) => {
    if (!isSiteUpdate(route.request())) {
      await route.continue();
      return;
    }
    await updateReleased;
    await route.fulfill({ status: 500, contentType: 'application/json', body: '{"error":"save_failed"}' });
  });

  const saveRequest = page.waitForRequest(isSiteUpdate);
  await page.locator('#widget-test-offset-increase').click();
  await expect(page.locator('#widget-test-summary-offset')).toHaveText('26');
  const request = await saveRequest;
  expect(JSON.parse(request.postData() || '{}')).toMatchObject({
    widget_bubble_side: 'right',
    widget_bubble_bottom_offset: 26
  });
  await expect(page.locator('#widget-test-status')).toHaveText('Saving…');
  releaseUpdate();
  await expect(page.locator('#widget-test-status')).toHaveText('Save failed.');
  const unchangedSite = await readSite();
  expect(unchangedSite ? unchangedSite.widget_bubble_bottom_offset : -1).toBe(16);
});
