// @ts-check
import { readFileSync } from 'node:fs';
import { stripTypeScriptTypes } from 'node:module';
import { test, expect } from '@playwright/test';
import { resolveTestConfig } from '../helpers/config.js';
import { buildAdminUser, buildUniqueEmail, buildUniqueName, buildUniqueOrigin, createTestSite, openDashboard, selectSite } from '../helpers/fixtures.js';
import { buildSessionCookie } from '../helpers/auth.js';
import { captureLocatorScreenshot, ensureScreenshotDirectory } from '../helpers/screenshot.js';
import { fetchPortfolioTrafficReportSchedule, savePortfolioTrafficReportSchedule } from '../helpers/api.js';

const config = resolveTestConfig();
const admin = buildAdminUser(config);
const locationRollup = JSON.parse(readFileSync(new URL('../fixtures/location-rollup.json', import.meta.url), 'utf8'));
const losAngelesPoint = locationRollup.points.find(point => point.city === 'Los Angeles');
const ipCityPoint = locationRollup.points.find(point => point.source === 'ip_geo');

/** Reads each body row of the Locations table as [location, source pill, unique visitors, page views]. */
async function readLocationTable(panel) {
  const table = panel.getByRole('table', { name: 'Locations' });
  await expect(table).toBeVisible();
  await expect(table.locator('thead th')).toHaveText(['Location', 'Unique visitors', 'Page views']);
  return table.locator('tbody tr').evaluateAll(rows => rows.map(row => {
    const pill = row.querySelector('.traffic-locations__source');
    const label = row.querySelector('.traffic-locations__label');
    if (!label) return [row.textContent.trim()];
    return [label.textContent, pill ? pill.textContent : '', ...[...row.querySelectorAll('td')].map(cell => cell.textContent)];
  }));
}

test('mobile world map displays one escaped Unicode selection label at phone width', async ({ page }, testInfo) => {
  const compile = name => stripTypeScriptTypes(readFileSync(new URL(`../../mobile/src/${name}.ts`, import.meta.url), 'utf8'));
  const moduleURL = source => `data:text/javascript;base64,${Buffer.from(source).toString('base64')}`;
  const worldURL = moduleURL(compile('location-world'));
  const { locationMapImage, locationMapMarkers } = await import(moduleURL(compile('location-map').replace('"./location-world"', JSON.stringify(worldURL))));
  const location = { ...losAngelesPoint, label: '東京 & <West> 🌍', latitude: 35.68, longitude: 139.65, unique_visitor_count: 8, visit_count: 12 };
  const markers = locationMapMarkers([location, { ...location, label: '12345678901234🌍long' }]);
  const colors = {surface:'#fff',surfaceAlt:'#eef3f1',muted:'#65726e',border:'#d8e0dd',teal:'#157f78',tealDark:'#0e5e59',ink:'#17211f'};
  const width = 375;
  const uri = locationMapImage([], markers, colors, width, markers[0]);
  expect(uri).toMatch(/^data:image\/svg\+xml;base64,/);
  const svg = Buffer.from(uri.split(',')[1], 'base64').toString('utf8');
  const labels = [...svg.matchAll(/class="traffic-map__bubble-label"[^>]*>([^<]+)</g)];
  expect(labels.map(match => match[1])).toEqual(['東京 &amp; &lt;West&gt; 🌍']);
  await page.setViewportSize({width,height:600});
  await page.setContent(`<img alt="Mobile world map" style="width:100%;aspect-ratio:2.4" src="${uri}">`);
  await expect.poll(() => page.getByAltText('Mobile world map').evaluate(image => /** @type {HTMLImageElement} */ (image).naturalWidth)).toBe(720);
  await expect(page.getByAltText('Mobile world map')).toBeVisible();
  await testInfo.attach('mobile-world-map', {body: await page.screenshot(), contentType: 'image/png'});
});

test('world map shades every reported country and plots edge points and IP city estimates from a limited region report', async ({ page }, testInfo) => {
  const site = await createTestSite(config, buildSessionCookie(config, admin), {
    name: buildUniqueName('Map parity'), allowedOrigin: buildUniqueOrigin('map-parity'), ownerEmail: config.adminEmail,
  });
  await page.route(`**/api/sites/${site.id}/visits/locations*`, route => route.fulfill({
    json: { ...locationRollup, site_id: site.id, interval: 'all', limit: 1 }
  }));
  await openDashboard(page, config, admin);
  await selectSite(page, site.id);
  await page.locator('#dashboard-section-tab-traffic').click();
  const locationsPanel = page.locator('#locations-map');
  const map = locationsPanel.getByRole('img', { name: /Visitor location map/ });
  await expect(map).toHaveAttribute('data-map-source', 'natural-earth-110m');
  await expect(map).toHaveAttribute('data-projection', 'equirectangular');
  const countries = map.locator('.traffic-map__country');
  await expect(countries).toHaveCount(2);
  const unitedStates = map.locator('.traffic-map__country[data-location-country="US"]');
  const canada = map.locator('.traffic-map__country[data-location-country="CA"]');
  await expect(unitedStates).toHaveAttribute('data-visit-count', '5');
  await expect(canada).toHaveAttribute('data-visit-count', '1');
  expect(Number(await unitedStates.getAttribute('fill-opacity'))).toBeGreaterThan(Number(await canada.getAttribute('fill-opacity')));
  await expect(map).toHaveAccessibleName(/Canada · 1 unique visitor · 1 page view/);
  expect(await readLocationTable(locationsPanel)).toEqual([['California, United States', 'Edge + IP', '2', '4']]);
  await expect(locationsPanel.locator('.traffic-locations__source[data-source="mixed_geo"]'))
    .toHaveAttribute('title', 'Trusted edge: 2 page views · IP estimate: 2 page views');

  await expect(map.locator('.traffic-map__marker')).toHaveCount(3);
  const mountainView = map.locator('circle[data-location-city="Mountain View"]');
  await expect(mountainView).toHaveAttribute('data-location-source', 'ip_geo');
  await expect(mountainView).toHaveAttribute('data-location-confidence', '0');
  await expect(mountainView).toHaveAttribute('data-latitude', '37.422');
  await expect(mountainView).toHaveAttribute('data-longitude', '-122.085');
  await expect(map).toHaveAccessibleName(/Mountain View, California · 1 unique visitor · 2 page views · IP estimate/);
  await expect(map).toHaveAccessibleName(/Los Angeles, California · 1 unique visitor · 1 page view · Trusted edge · Confidence 95/);
  await expect(locationsPanel).toContainText('Cities from IP addresses are estimates.');
  await expect(locationsPanel.getByRole('link', { name: 'IP geolocation by DB-IP' })).toBeVisible();
  const losAngeles = map.locator('circle[data-location-city="Los Angeles"]');
  const sanFrancisco = map.locator('circle[data-location-city="San Francisco"]');
  await expect(losAngeles).toHaveAttribute('cx', '162.93');
  await expect(losAngeles).toHaveAttribute('cy', '93.25');
  await expect(sanFrancisco).toHaveAttribute('cx', '155.97');
  await expect(sanFrancisco).toHaveAttribute('cy', '87.04');
  await expect(map.locator('.traffic-map__bubble-label')).toHaveText(['Mountain View', 'Los Angeles', 'San Francisco']);
  await expectSeparateLabels(map);
  for (const width of [375, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    await expect(map).toBeVisible();
    expect(await map.evaluate(element => element.getBoundingClientRect().right)).toBeLessThanOrEqual(width);
  }
  await testInfo.attach('map-location-precision', { body: await locationsPanel.screenshot(), contentType: 'image/png' });
});

test('web map keeps a trusted point and lists unresolved and missing location context below it', async ({ page }) => {
  const site = await createTestSite(config, buildSessionCookie(config, admin), {
    name: buildUniqueName('Location signals'), allowedOrigin: buildUniqueOrigin('location-signals'), ownerEmail: config.adminEmail,
  });
  const context = {
    ...locationRollup.locations[0], source: 'unknown', country: '', region: '', visit_count: 1, unique_visitor_count: 1,
  };
  await page.route(`**/api/sites/${site.id}/visits/locations*`, route => route.fulfill({ json: {
    site_id: site.id, interval: 'all', limit: 10, country_totals: [], uses_ip_geolocation: false,
    locations: [
      { ...context, label: 'Country unresolved', signal: 'edge_country_unresolved', source_counts: [{ source: 'edge_geo', visit_count: 1 }] },
      { ...context, label: 'Unknown location', signal: 'missing_signal', source_counts: [{ source: 'unknown', visit_count: 1 }] },
    ],
    points: [{
      ...losAngelesPoint, label: 'Edge coordinates', signal: 'cloudflare',
      country: '', region: '', city: '', confidence: 88, areas: [],
    }],
  } }));
  await openDashboard(page, config, admin);
  await selectSite(page, site.id);
  await page.locator('#dashboard-section-tab-traffic').click();
  const locations = page.locator('#locations-map');
  const map = locations.getByRole('img', { name: /Visitor location map/ });
  await expect(map.locator('.traffic-map__marker')).toHaveCount(1);
  await expect(map.locator('.traffic-map__country')).toHaveCount(0);
  expect(await readLocationTable(locations)).toEqual([
    ['Not on the map'],
    ['Country unresolved', '', '1', '1'],
    ['Unknown location', '', '1', '1'],
  ]);
});

test('web Locations table ranks areas with source pills and lists browser signals apart', async ({ page }, testInfo) => {
  const site = await createTestSite(config, buildSessionCookie(config, admin), {
    name: buildUniqueName('Map precision'), allowedOrigin: buildUniqueOrigin('map-precision'), ownerEmail: config.adminEmail,
  });
  const california = locationRollup.locations[0];
  const area = (label, country, region, source, visitors, views) => ({
    ...california, label, country, region, source, signal: source === 'edge_geo' ? 'cloudflare' : 'https://db-ip.com',
    unique_visitor_count: visitors, visit_count: views, source_counts: [{ source, visit_count: views }],
  });
  const weakHints = [
    { ...california, label: 'Japan', source: 'locale', signal: 'JP', country: 'JP', region: '', latitude: 36, longitude: 138, confidence: 35, unique_visitor_count: 9, visit_count: 1294, source_counts: [] },
    { ...california, label: 'London', source: 'timezone', signal: 'Europe/London', country: 'GB', region: '', latitude: 51.5072, longitude: -0.1276, confidence: 60, unique_visitor_count: 1, visit_count: 1, source_counts: [] },
    { ...california, label: 'Local network', source: 'network', signal: 'private_ip', country: '', region: '', confidence: 0, unique_visitor_count: 1, visit_count: 1, source_counts: [] },
  ];
  await page.route(`**/api/sites/${site.id}/visits/locations*`, route => route.fulfill({ json: {
    ...locationRollup,
    site_id: site.id,
    interval: 'all',
    limit: 10,
    locations: [
      area('California, United States', 'US', 'California', 'ip_geo', 5, 841),
      area('New York, United States', 'US', 'New York', 'edge_geo', 5, 10),
      area('Singapore', 'SG', '', 'ip_geo', 1, 2),
      ...weakHints,
    ],
    country_totals: [...locationRollup.country_totals, { country: 'SG', label: 'Singapore', visit_count: 2, unique_visitor_count: 1 }],
    points: [ipCityPoint]
  } }));
  await openDashboard(page, config, admin, { localStorage: { loopaware_public_theme: 'dark' } });
  await selectSite(page, site.id);
  await page.locator('#dashboard-section-tab-traffic').click();
  const locationsPanel = page.locator('#locations-map');
  const map = locationsPanel.getByRole('img', { name: /Visitor location map/ });
  await expect(map).toBeVisible();
  await expect(map.locator('.traffic-map__country')).toHaveCount(2);
  await expect(map.locator('.traffic-map__marker')).toHaveCount(1);
  await expect(locationsPanel).toContainText('Country shading shows page views across the selected interval.');
  await expect(locationsPanel.getByRole('list')).toHaveCount(0);
  expect(await readLocationTable(locationsPanel)).toEqual([
    ['California, United States', 'IP estimate', '5', '841'],
    ['New York, United States', 'Edge', '5', '10'],
    ['Singapore', 'IP estimate', '1', '2'],
    ['Not on the map'],
    ['Japan', 'Browser language', '9', '1,294'],
    ['Europe/London', 'Browser time zone', '1', '1'],
    ['Local network', '', '1', '1'],
  ]);
  const attribution = locationsPanel.getByRole('link', { name: 'IP geolocation by DB-IP' });
  await expect(attribution).toHaveAttribute('href', 'https://db-ip.com');
  await expect(attribution).toHaveCSS('font-size', '10px');
  await expect(attribution).toBeVisible();
  for (const width of [375, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    const table = locationsPanel.getByRole('table', { name: 'Locations' });
    expect(await table.evaluate(element => element.getBoundingClientRect().right)).toBeLessThanOrEqual(width);
    await captureLocatorScreenshot(locationsPanel, ensureScreenshotDirectory(testInfo), `locations-table-dark-${width}`);
  }
});

test('web Locations panel lists signals without a map and shows the placeholder without data', async ({ page }) => {
  const site = await createTestSite(config, buildSessionCookie(config, admin), {
    name: buildUniqueName('Unmapped locations'), allowedOrigin: buildUniqueOrigin('unmapped-locations'), ownerEmail: config.adminEmail,
  });
  const california = locationRollup.locations[0];
  let report = {
    ...locationRollup,
    site_id: site.id,
    interval: 'all',
    uses_ip_geolocation: false,
    locations: [{ ...california, label: 'Japan', source: 'locale', signal: 'JP', country: 'JP', region: '', confidence: 35, source_counts: [] }],
    country_totals: [],
    points: []
  };
  await page.route(`**/api/sites/${site.id}/visits/locations*`, route => route.fulfill({ json: report }));
  await openDashboard(page, config, admin);
  await selectSite(page, site.id);
  await page.locator('#dashboard-section-tab-traffic').click();
  const locationsPanel = page.locator('#locations-map');
  expect(await readLocationTable(locationsPanel)).toEqual([['Not on the map'], ['Japan', 'Browser language', '2', '4']]);
  await expect(locationsPanel.locator('svg')).toHaveCount(0);

  report = { ...report, locations: [] };
  await page.locator('label[for="traffic-interval-7days"]').click();
  await expect(locationsPanel).toHaveText('No location data yet.');
  await expect(locationsPanel.getByRole('link', { name: 'IP geolocation by DB-IP' })).toHaveCount(0);
});

test('web map keeps dense IP city labels apart and explains mixed evidence', async ({ page }, testInfo) => {
  const site = await createTestSite(config, buildSessionCookie(config, admin), {
    name: buildUniqueName('Dense cities'), allowedOrigin: buildUniqueOrigin('dense-cities'), ownerEmail: config.adminEmail,
  });
  const cities = ['San Jose', 'Palo Alto', 'Sunnyvale', 'Santa Clara', 'Fremont', 'Oakland', 'Berkeley', 'San Mateo', 'Redwood City'];
  const points = cities.map((city, index) => ({
    ...ipCityPoint, label: `${city}, California`, city,
    latitude: 37.2 + index * 0.07, longitude: -122.3 + index * 0.05, visit_count: 20 - index,
    source_counts: [{ source: 'ip_geo', visit_count: 20 - index }],
  }));
  points.push({
    ...losAngelesPoint, source: 'mixed_geo', signal: 'https://db-ip.com', visit_count: 3,
    source_counts: [{ source: 'edge_geo', visit_count: 1 }, { source: 'ip_geo', visit_count: 2 }],
  });
  await page.route(`**/api/sites/${site.id}/visits/locations*`, route => route.fulfill({
    json: { ...locationRollup, site_id: site.id, interval: 'all', limit: 10, points },
  }));
  await openDashboard(page, config, admin);
  await selectSite(page, site.id);
  await page.locator('#dashboard-section-tab-traffic').click();
  const locationsPanel = page.locator('#locations-map');
  const map = locationsPanel.getByRole('img', { name: /Visitor location map/ });
  await expect(map.locator('.traffic-map__bubble')).toHaveCount(10);
  await expect(map).toHaveAccessibleName(/Los Angeles, California · 1 unique visitor · 3 page views · Trusted edge and IP estimate · Edge confidence 95/);
  for (const city of cities) {
    await expect(map).toHaveAccessibleName(new RegExp(`${city}, California · 1 unique visitor · \\d+ page views · IP estimate`));
  }
  await expectSeparateLabels(map);
  await expect(map.locator('.traffic-map__bubble-label').first()).toHaveText('San Jose');
  const labelOffsets = await map.locator('.traffic-map__marker').evaluateAll(markers => markers
    .filter(marker => marker.querySelector('.traffic-map__label-box'))
    .map(marker => {
      const bubble = marker.querySelector('.traffic-map__bubble');
      const box = marker.querySelector('.traffic-map__label-box');
      return Math.abs(Number(box.getAttribute('y')) + 11 - Number(bubble.getAttribute('cy')));
    }));
  expect(labelOffsets.length).toBeGreaterThanOrEqual(3);
  expect(Math.max(...labelOffsets), 'labels stay near their bubbles').toBeLessThanOrEqual(140);
  for (const width of [375, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    await expect(map).toBeVisible();
    expect(await map.evaluate(element => element.getBoundingClientRect().right)).toBeLessThanOrEqual(width);
  }
  await testInfo.attach('dense-ip-city-labels', { body: await locationsPanel.screenshot(), contentType: 'image/png' });
});

test('web map rejects an IP city estimate that claims a confidence', async ({ page }) => {
  const site = await createTestSite(config, buildSessionCookie(config, admin), {
    name: buildUniqueName('Invalid estimate'), allowedOrigin: buildUniqueOrigin('invalid-estimate'), ownerEmail: config.adminEmail,
  });
  await page.route(`**/api/sites/${site.id}/visits/locations*`, route => route.fulfill({
    json: { ...locationRollup, site_id: site.id, interval: 'all', limit: 1, points: [{ ...ipCityPoint, confidence: 60 }] },
  }));
  await openDashboard(page, config, admin);
  await selectSite(page, site.id);
  await page.locator('#dashboard-section-tab-traffic').click();
  await expect(page.locator('#locations-map')).toContainText('Could not load the locations report. The response was invalid.');
  await expect(page.locator('#locations-map svg')).toHaveCount(0);
});

/** @param {import('@playwright/test').Locator} map */
async function expectSeparateLabels(map) {
  const boxes = await map.locator('.traffic-map__label-box').evaluateAll(elements => elements.map(element => ({
    left: Number(element.getAttribute('x')), top: Number(element.getAttribute('y')),
    right: Number(element.getAttribute('x')) + Number(element.getAttribute('width')),
    bottom: Number(element.getAttribute('y')) + Number(element.getAttribute('height')),
  })));
  expect(boxes.length).toBeGreaterThan(0);
  boxes.forEach((box, index) => boxes.slice(index + 1).forEach(other => {
    const overlaps = box.left < other.right && box.right > other.left && box.top < other.bottom && box.bottom > other.top;
    expect(overlaps, `label ${JSON.stringify(box)} overlaps ${JSON.stringify(other)}`).toBe(false);
  }));
}

test('header statistics stays left of the avatar without dashboard back buttons', async ({ page }, testInfo) => {
  const site = await createTestSite(config, buildSessionCookie(config, admin), {
    name: buildUniqueName('Header reports'), allowedOrigin: buildUniqueOrigin('header-reports'), ownerEmail: config.adminEmail,
  });
  await openDashboard(page, config, admin);
  await selectSite(page, site.id);
  await page.locator('#dashboard-section-tab-traffic').click();
  const statistics = page.getByRole('button', { name: 'Statistics', exact: true });
  await expect(statistics).toBeVisible();
  for (const width of [375, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    const avatar = await page.locator('mpr-user[data-loopaware-user-menu="true"]').boundingBox();
    const icon = await statistics.boundingBox();
    expect(avatar).not.toBeNull(); expect(icon).not.toBeNull();
    expect(icon.x + icon.width).toBeLessThanOrEqual(avatar.x);
  }
  await statistics.click();
  await expect(page.locator('#all-sites-traffic-view')).toBeVisible();
  await expect(page.locator('#global-traffic-report-library')).toBeVisible();
  await expect(page.getByRole('button', { name: /Back to (site )?dashboard/ })).toHaveCount(0);
  const dashboard = page.getByRole('button', { name: 'Dashboard', exact: true });
  await expect(dashboard.locator('i')).toHaveClass('bi bi-speedometer2');
  await testInfo.attach('reports-header', { body: await page.locator('mpr-header').screenshot(), contentType: 'image/png' });
  await dashboard.click();
  await expect(page.locator('#site-dashboard-view')).toBeVisible();
  await expect(statistics.locator('i')).toHaveClass('bi bi-bar-chart-line');
  await expect(page.locator(`#sites-list [data-site-id="${site.id}"]`)).toHaveClass(/active/);
  await expect(page.locator('#dashboard-section-tab-traffic')).toHaveAttribute('aria-selected', 'true');
});

for (const writeState of ['pending', 'in-flight', 'failed']) {
  test(`header dashboard navigation retains ${writeState} report schedule edits`, async ({ page }) => {
    const user = buildAdminUser(config, { email: buildUniqueEmail('statistics-schedule') });
    const cookie = buildSessionCookie(config, user);
    await createTestSite(config, cookie, {
      name: buildUniqueName('Statistics schedule'),
      allowedOrigin: buildUniqueOrigin('statistics-schedule'),
      ownerEmail: user.email,
    });
    await savePortfolioTrafficReportSchedule(config, cookie, {
      enabled: true, frequency: 'daily', recipient_email: user.email,
      timezone: 'Pacific/Honolulu', send_hour: 7, send_minute: 15, weekday: 1, month_day: 1,
    });
    await openDashboard(page, config, user);
    const statistics = page.getByRole('button', { name: 'Statistics', exact: true });
    await statistics.click();
    const sendTime = page.locator('#all-sites-traffic-report-send-time');
    await expect(sendTime).toHaveValue('07:15');

    await page.clock.pauseAt(new Date());
    await sendTime.fill('13:25');
    const dashboard = page.getByRole('button', { name: 'Dashboard', exact: true });
    let expectedTime = '13:25';
    let expectedHour = 13;
    let expectedMinute = 25;
    /** @type {() => void} */
    let releaseWrite = () => {};
    if (writeState === 'in-flight') {
      const gate = new Promise(resolve => { releaseWrite = () => resolve(undefined); });
      await page.route('**/api/reports/traffic/portfolio/schedule*', async route => {
        if (route.request().method() === 'PUT') {
          await gate;
        }
        await route.continue();
      });
      const started = page.waitForRequest(request => request.method() === 'PUT' && request.url().includes('/portfolio/schedule'));
      await page.clock.runFor(1000);
      await started;
      await sendTime.fill('14:35');
      expectedTime = '14:35';
      expectedHour = 14;
      expectedMinute = 35;
    } else if (writeState === 'failed') {
      await page.route('**/api/reports/traffic/portfolio/schedule*', route => route.fulfill({
        status: 503, contentType: 'application/json', body: JSON.stringify({ error: 'save_failed' }),
      }), { times: 1 });
    }
    await dashboard.click();
    if (writeState === 'in-flight') {
      await expect(page.locator('#all-sites-traffic-view')).toBeVisible();
      releaseWrite();
    } else if (writeState === 'failed') {
      await expect(page.locator('#all-sites-traffic-report-status')).toHaveText('Failed to save site.');
      await expect(page.locator('#all-sites-traffic-view')).toBeVisible();
      await expect(sendTime).toHaveValue(expectedTime);
      await dashboard.click();
    }
    await expect(page.locator('#site-dashboard-view')).toBeVisible();
    await expect(page.locator('#dashboard-section-tab-traffic')).toHaveAttribute('aria-selected', 'true');
    await expect.poll(async () => {
      const schedule = await fetchPortfolioTrafficReportSchedule(config, cookie);
      return { send_hour: schedule.send_hour, send_minute: schedule.send_minute, timezone: schedule.timezone };
    }).toEqual({ send_hour: expectedHour, send_minute: expectedMinute, timezone: 'Pacific/Honolulu' });

    await statistics.click();
    await expect(sendTime).toHaveValue(expectedTime);
  });
}

for (const trafficProfile of ['detailed', 'aggregate']) {
  test(`seven days controls ${trafficProfile} traffic and export across navigation`, async ({ page }) => {
    const cookie = buildSessionCookie(config, admin);
    const site = await createTestSite(config, cookie, {
      name: buildUniqueName('Seven days'), allowedOrigin: buildUniqueOrigin('seven-days'), ownerEmail: config.adminEmail,
      trafficProfile,
    });
    const other = await createTestSite(config, cookie, {
      name: buildUniqueName('Other window'), allowedOrigin: buildUniqueOrigin('other-window'), ownerEmail: config.adminEmail,
      trafficProfile,
    });
    await openDashboard(page, config, admin);
    await selectSite(page, site.id);
    await page.locator('#dashboard-section-tab-traffic').click();
    const requests = [];
    page.on('request', request => { if (request.url().includes(`/api/sites/${site.id}/visits/`)) requests.push(new URL(request.url())); });
    const siteSevenDays = page.getByRole('group', { name: 'Traffic interval', exact: true }).getByText('7 days', { exact: true });
    await expect(siteSevenDays).toBeVisible();
    await siteSevenDays.click();
    await expect(page.locator('#traffic-interval-7days')).toBeChecked();
    const suffixes = trafficProfile === 'detailed' ? ['stats', 'trend', 'engagement', 'attribution', 'devices', 'locations'] : ['stats', 'trend'];
    for (const suffix of suffixes) {
      await expect.poll(() => requests.some(url => url.pathname.endsWith(`/visits/${suffix}`) && url.searchParams.get('interval') === '7days')).toBe(true);
    }
    if (trafficProfile === 'detailed') {
      const exported = page.context().waitForEvent('request', request => request.url().includes(`/api/sites/${site.id}/visits/export?interval=7days`));
      await page.locator('#traffic-export-button').click();
      await exported;
    } else {
      expect(requests.some(url => /\/(locations|devices|attribution|engagement)$/.test(url.pathname))).toBe(false);
      await expect(page.locator('#locations-map svg')).toHaveCount(0);
      await expect(page.locator('#locations-map')).toContainText('Unavailable for daily counts');
    }
    await page.getByRole('button', { name: 'Statistics', exact: true }).click();
    await page.getByRole('button', { name: 'Dashboard', exact: true }).click();
    await expect(page.locator('#traffic-interval-7days')).toBeChecked();
    const nextStats = page.waitForRequest(request => request.url().includes(`/api/sites/${other.id}/visits/stats?interval=7days`));
    await selectSite(page, other.id);
    await nextStats;
    await expect(page.locator('#traffic-interval-7days')).toBeChecked();
  });
}
