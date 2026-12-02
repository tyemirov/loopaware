// @ts-check
import { test, expect } from '@playwright/test';
import { randomUUID } from 'node:crypto';
import { resolveTestConfig } from '../helpers/config.js';
import { buildSessionCookie } from '../helpers/auth.js';
import { apiRequest, collectVisit, createPortfolioTrafficReport, fetchPortfolioTrafficReport } from '../helpers/api.js';
import { buildAdminUser, buildUniqueEmail, buildUniqueOrigin, createTestSite, openDashboard } from '../helpers/fixtures.js';
import { captureLocatorScreenshot, ensureScreenshotDirectory } from '../helpers/screenshot.js';

const config = resolveTestConfig();
const reportChartSelector = '#all-sites-traffic-trend-chart';

/** @param {import('@playwright/test').Page} page */
function reportDateRange(page) {
  return page.getByRole('group', { name: 'Date range', exact: true });
}

async function openInteractiveReport(page) {
  const { owner, cookie, site } = await createDailyCountOwner();
  const detailed = await createTestSite(config, cookie, {
    name: 'Detailed hover traffic', allowedOrigin: buildUniqueOrigin('hover-detailed'), ownerEmail: owner.email
  });
  const report = await fetchPortfolioTrafficReport(config, cookie, undefined);
  const trend = [
    { date: '2026-11-01', page_views: 8, unique_visitors: 2 },
    { date: '2026-11-02', page_views: 21, unique_visitors: 3 },
    { date: '2026-11-10', page_views: 15, unique_visitors: 1 }
  ];
  await page.route(/\/api\/reports\/traffic\/portfolio(?:\?|$)/, route => route.fulfill({
    json: {
      ...report, visit_count: 44, unique_visitor_count: 3, trend,
      sites: report.sites.map(row => ({ ...row, visit_count: row.site_id === site.id ? 10 : 34, unique_visitor_count: row.site_id === detailed.id ? 3 : 0 }))
    }
  }));
  await openDashboard(page, config, owner, { localStorage: { loopaware_public_theme: 'dark' } });
  await page.locator('#header-statistics-button').click();
  const chart = page.locator(reportChartSelector);
  await expect(chart.locator('svg circle')).toHaveCount(6);
  return chart;
}

async function hoverTrendDate(page, chart, pointIndex) {
  const graph = chart.getByRole('img');
  await graph.evaluate(element => element.scrollIntoView({ block: 'center', inline: 'nearest', behavior: 'instant' }));
  const markerBox = await graph.locator('circle').nth(pointIndex).boundingBox();
  const graphBox = await graph.boundingBox();
  const position = { x: markerBox.x + markerBox.width / 2, y: graphBox.y + graphBox.height / 2 };
  expect(await graph.evaluate((element, point) => element.contains(document.elementFromPoint(point.x, point.y)), position)).toBe(true);
  await page.mouse.move(position.x, position.y);
}

test('report plot shows date and exact Visits and Unique values on hover and keyboard navigation', async ({ page }) => {
  const chart = await openInteractiveReport(page);
  const graph = chart.getByRole('img');
  const tooltip = chart.getByRole('tooltip');
  await hoverTrendDate(page, chart, 1);
  await expect(tooltip).toBeVisible();
  await expect(tooltip).toContainText('2026-11-02');
  await expect(tooltip).toContainText('Visits: 21');
  await expect(tooltip).toContainText('Unique: 3');
  await expect(chart.locator(':scope > .d-flex')).toHaveText(/Visits.*Unique/);
  await captureLocatorScreenshot(chart, ensureScreenshotDirectory('dashboard-I065'), 'hover-values');
  await hoverTrendDate(page, chart, 0);
  await expect(tooltip).toContainText('Visits: 8');
  await expect(tooltip).toContainText('Unique: 2');
  const graphBox = await graph.boundingBox();
  await page.mouse.move(graphBox.x - 4, graphBox.y - 4);
  await expect(tooltip).toBeHidden();
  await graph.focus();
  await expect(tooltip).toContainText('2026-11-10');
  await graph.press('ArrowLeft');
  await expect(tooltip).toContainText('Visits: 21');
  await graph.press('Home');
  await expect(tooltip).toContainText('Visits: 8');
  await graph.press('End');
  await expect(tooltip).toContainText('Visits: 15');
  await graph.press('Escape');
  await expect(tooltip).toBeHidden();
  await page.setViewportSize({ width: 390, height: 844 });
  await hoverTrendDate(page, chart, 2);
  await expect(tooltip).toContainText('Visits: 15');
  const tooltipBox = await tooltip.boundingBox();
  const chartBox = await chart.boundingBox();
  expect(tooltipBox.x).toBeGreaterThanOrEqual(chartBox.x);
  expect(tooltipBox.x + tooltipBox.width).toBeLessThanOrEqual(chartBox.x + chartBox.width);
  const dateLineCount = await tooltip.evaluate(element => {
    const range = document.createRange();
    range.setStart(element.firstChild, 0);
    range.setEnd(element.firstChild, '2026-11-10 (UTC)'.length);
    return range.getClientRects().length;
  });
  expect(dateLineCount).toBe(1);
  await captureLocatorScreenshot(chart, ensureScreenshotDirectory('dashboard-I065'), 'hover-values-narrow');
  await page.getByRole('button', { name: 'Dashboard', exact: true }).click();
  await page.getByRole('button', { name: 'Statistics', exact: true }).click();
  await expect(chart.locator('svg circle')).toHaveCount(6);
  await expect(tooltip).toBeHidden();
  await hoverTrendDate(page, chart, 0);
  await expect(tooltip).toContainText('Visits: 8');
});

test.describe('touch report graph', () => {
  test.use({ hasTouch: true });
  test('tapping the plot shows the nearest daily values', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    const chart = await openInteractiveReport(page);
    const graph = chart.getByRole('img');
    await graph.evaluate(element => element.scrollIntoView({ block: 'center', inline: 'nearest', behavior: 'instant' }));
    const graphBox = await graph.boundingBox();
    const firstBox = await graph.locator('circle').first().boundingBox();
    await graph.tap({ position: { x: firstBox.x + firstBox.width / 2 - graphBox.x, y: graphBox.height / 2 } });
    await expect(chart.getByRole('tooltip')).toContainText('Visits: 8');
    await expect(chart.getByRole('tooltip')).toContainText('Unique: 2');
    const markerBox = await graph.locator('circle').nth(2).boundingBox();
    await graph.tap({ position: { x: markerBox.x + markerBox.width / 2 - graphBox.x, y: graphBox.height / 2 } });
    await expect(chart.getByRole('tooltip')).toContainText('Visits: 15');
    await expect(chart.getByRole('tooltip')).toContainText('Unique: 1');
  });
});

async function createDailyCountOwner() {
  const owner = buildAdminUser(config, { email: buildUniqueEmail('trend-owner') });
  const cookie = buildSessionCookie(config, owner);
  const site = await createTestSite(config, cookie, {
    name: 'Daily counts', allowedOrigin: buildUniqueOrigin('trend-counts'), ownerEmail: owner.email, trafficProfile: 'aggregate'
  });
  return { owner, cookie, site };
}

async function countRequest(site) {
  const { response } = await apiRequest({
    baseURL: config.baseURL, path: `/public/sites/${site.id}/visit-counts`, method: 'POST', origin: site.allowed_origin, body: {}
  });
  expect(response.status).toBe(204);
}

/** @param {import('@playwright/test').Page} page */
async function openEditableReport(page) {
  const { owner, cookie, site } = await createDailyCountOwner();
  const excludedSite = await createTestSite(config, cookie, {
    name: 'Detailed report site', allowedOrigin: buildUniqueOrigin('editable-report'), ownerEmail: owner.email
  });
  const report = await createPortfolioTrafficReport(config, cookie, { name: 'Editable report', site_ids: [site.id, excludedSite.id] });
  await openDashboard(page, config, owner);
  await page.getByRole('button', { name: 'Statistics', exact: true }).click();
  await page.getByRole('button', { name: /Editable report/ }).click();
  const siteNames = page.locator('#all-sites-traffic-sites-table-body td:first-child');
  await expect(siteNames).toHaveText([site.name, excludedSite.name]);

  return {
    site, report, siteNames,
    checkbox: page.getByRole('checkbox', { name: excludedSite.name }),
    definitionPath: `/api/reports/traffic/portfolio/reports/${report.id}`
  };
}

test('report keeps failed included-site edits visible across date range changes and navigation', async ({ page }) => {
  const { site, report, siteNames, checkbox, definitionPath } = await openEditableReport(page);
  const range = reportDateRange(page);
  const status = page.locator('#all-sites-traffic-status');
  const saveError = 'Provide a report name and valid sites.';
  const previewDays = [];
  page.on('request', request => {
    const url = new URL(request.url());
    if (url.pathname === '/api/reports/traffic/portfolio' && url.searchParams.get('report_id') === report.id) {
      previewDays.push(url.searchParams.get('days'));
    }
  });
  await page.route(`**${definitionPath}`, route => route.fulfill({
    status: 400, json: { error: 'invalid_portfolio_traffic_report' }
  }), { times: 1 });

  await checkbox.uncheck();
  await expect(status).toHaveText(saveError);
  await range.getByText('7 days', { exact: true }).click();
  await expect(status).toHaveText(saveError);
  await expect(status).toBeVisible();
  await expect(siteNames).toHaveCount(0);

  await page.getByRole('button', { name: 'Dashboard', exact: true }).click();
  await page.getByRole('button', { name: 'Statistics', exact: true }).click();
  await expect(range.getByRole('radio', { name: '7 days' })).toBeEnabled();
  await expect(range.getByRole('radio', { name: '7 days' })).toBeChecked();
  await expect(status).toHaveText(saveError);
  await expect(checkbox).not.toBeChecked();
  await expect(siteNames).toHaveCount(0);

  const nameInput = page.locator('#global-traffic-report-name');
  await nameInput.fill('Recovered report');
  await nameInput.blur();
  await expect(siteNames).toHaveText([site.name]);
  await expect(page.locator(reportChartSelector).locator('circle')).toHaveCount(14);
  await expect(status).toBeHidden();
  expect(previewDays).toEqual(['7']);
});

test('report preview refreshes after a rename queued behind an included-site change', async ({ page }) => {
  const { site, siteNames, checkbox, definitionPath } = await openEditableReport(page);
  const status = page.locator('#all-sites-traffic-status');
  const definitionRoute = `**${definitionPath}`;
  let releaseFirstWrite = () => {};
  const firstWriteGate = new Promise(resolve => { releaseFirstWrite = () => resolve(undefined); });
  let writes = 0;
  await page.route(definitionRoute, async route => {
    writes += 1;
    if (writes === 1) {
      await firstWriteGate;
    }
    await route.continue();
  });

  try {
    const siteSave = page.waitForRequest(request => request.method() === 'PUT' && new URL(request.url()).pathname === definitionPath);
    await checkbox.uncheck();
    expect((await siteSave).postDataJSON().site_ids).toEqual([site.id]);
    await expect(status).toHaveText('Saving report…');
    const name = 'Renamed report';
    const nameSave = page.waitForResponse(response => response.request().method() === 'PUT' &&
      new URL(response.url()).pathname === definitionPath && response.request().postDataJSON().name === name);
    const nameInput = page.locator('#global-traffic-report-name');
    await nameInput.fill(name);
    await nameInput.blur();
    releaseFirstWrite();

    expect((await nameSave).ok()).toBe(true);
    await expect(siteNames).toHaveText([site.name]);
    await expect(status).toBeHidden();
  } finally {
    releaseFirstWrite();
    await page.unrouteAll({ behavior: 'wait' });
  }
});

test('global report site columns sort in both directions and keep the order across date ranges', async ({ page }) => {
  const { owner, cookie, site } = await createDailyCountOwner();
  await countRequest(site);
  const returningVisitor = randomUUID();
  for (const [name, visitors] of /** @type {const} */ ([
    ['Alpha repeat', [returningVisitor, returningVisitor, returningVisitor]],
    ['Beta detail', [randomUUID()]],
    ['Zulu reach', [randomUUID(), randomUUID()]],
  ])) {
    const detailed = await createTestSite(config, cookie, {
      name, allowedOrigin: buildUniqueOrigin('sort-traffic'), ownerEmail: owner.email
    });
    for (const visitorId of visitors) {
      await collectVisit(config, detailed, { url: `${detailed.allowed_origin}/`, visitorId });
    }
  }

  await page.setViewportSize({ width: 390, height: 844 });
  await openDashboard(page, config, owner);
  await page.getByRole('button', { name: 'Statistics', exact: true }).click();
  const table = page.locator('#all-sites-traffic-preview-content table');
  const siteNames = table.locator('tbody td:first-child');
  const header = name => table.getByRole('columnheader', { name, exact: true });
  const sortButton = name => header(name).getByRole('button');
  const expectOrder = async (name, direction, names) => {
    await expect(header(name)).toHaveAttribute('aria-sort', direction);
    await expect(table.locator('th[aria-sort]')).toHaveCount(1);
    await expect(table.locator('.report-site-sort-arrow').filter({ hasText: /[↑↓]/ })).toHaveText(direction === 'ascending' ? '↑' : '↓');
    await expect(siteNames).toHaveText(names);
  };

  await expectOrder('Visits', 'descending', ['Alpha repeat', 'Zulu reach', 'Beta detail', site.name]);
  await sortButton('Visits').click();
  await expectOrder('Visits', 'ascending', ['Beta detail', site.name, 'Zulu reach', 'Alpha repeat']);
  await sortButton('Visitors').click();
  await expectOrder('Visitors', 'descending', ['Zulu reach', 'Alpha repeat', 'Beta detail', site.name]);
  await sortButton('Visitors').press('Enter');
  await expectOrder('Visitors', 'ascending', [site.name, 'Alpha repeat', 'Beta detail', 'Zulu reach']);

  await reportDateRange(page).getByText('7 days', { exact: true }).click();
  await expect(page.locator(reportChartSelector).locator('circle')).toHaveCount(14);
  await expectOrder('Visitors', 'ascending', [site.name, 'Alpha repeat', 'Beta detail', 'Zulu reach']);

  await sortButton('Sites').click();
  await expectOrder('Sites', 'ascending', ['Alpha repeat', 'Beta detail', site.name, 'Zulu reach']);
  await sortButton('Sites').press('Space');
  await expectOrder('Sites', 'descending', ['Zulu reach', site.name, 'Beta detail', 'Alpha repeat']);
  await page.getByRole('button', { name: 'Dashboard', exact: true }).click();
  await page.getByRole('button', { name: 'Statistics', exact: true }).click();
  await expectOrder('Sites', 'descending', ['Zulu reach', site.name, 'Beta detail', 'Alpha repeat']);
});

test('global report date range segments update the trend, totals, and site rows', async ({ page }) => {
  const { owner, cookie, site } = await createDailyCountOwner();
  await countRequest(site);
  const detailedSite = await createTestSite(config, cookie, {
    name: 'Detailed range traffic', allowedOrigin: buildUniqueOrigin('range-detailed'), ownerEmail: owner.email
  });
  await collectVisit(config, detailedSite, { url: `${detailedSite.allowed_origin}/`, visitorId: randomUUID() });
  const customReport = await createPortfolioTrafficReport(config, cookie, { name: 'Daily counts report', site_ids: [site.id] });

  await page.setViewportSize({ width: 390, height: 844 });
  await openDashboard(page, config, owner);
  await page.getByRole('button', { name: 'Statistics', exact: true }).click();
  const range = reportDateRange(page);
  const selectedRange = range.getByRole('radio', { checked: true });
  const points = page.locator(reportChartSelector).getByRole('img').locator('circle');
  const rows = page.locator('#all-sites-traffic-sites-table-body tr');
  const visits = page.locator('#all-sites-visit-count');
  const unique = page.locator('#all-sites-unique-visitor-count');

  const waitForWindow = (days, reportId = 'all-sites-traffic') => page.waitForResponse(response => {
    const url = new URL(response.url());
    return url.pathname === '/api/reports/traffic/portfolio' && url.searchParams.get('days') === days &&
      url.searchParams.get('report_id') === reportId && response.ok();
  });

  await expect(range.getByRole('radio')).toHaveCount(3);
  for (const label of ['1 day', '7 days', '30 days']) {
    await expect(range.getByText(label, { exact: true })).toBeVisible();
  }
  const rangeBox = await range.boundingBox();
  expect(rangeBox.x).toBeGreaterThanOrEqual(0);
  expect(rangeBox.x + rangeBox.width).toBeLessThanOrEqual(390);
  await expect(selectedRange).toHaveAccessibleName('30 days');
  await expect(points).toHaveCount(60);
  for (const days of [7, 1, 30, 7]) {
    const label = days === 1 ? '1 day' : `${days} days`;
    const responsePromise = waitForWindow(String(days));
    if (days === 7) {
      await range.getByRole('radio', { name: '30 days' }).press('ArrowLeft');
    } else {
      await range.getByText(label, { exact: true }).click();
    }
    await expect(selectedRange).toHaveAccessibleName(label);
    const response = await responsePromise;
    const report = await response.json();
    expect(report.days).toBe(days);
    await expect(points).toHaveCount(days * 2);
    await expect(visits).toHaveText(`${report.visit_count} visits`);
    await expect(unique).toHaveText(`${report.unique_visitor_count} unique`);
    await expect(rows).toHaveCount(2);
    for (const siteReport of report.sites) {
      const { site_name: name, visit_count: visits, unique_visitor_count: unique } = siteReport;
      await expect(rows.filter({ hasText: name }).getByRole('cell')).toHaveText([name, String(visits), String(unique)]);
    }
  }

  const customResponse = waitForWindow('7', customReport.id);
  await page.getByRole('button', { name: /Daily counts report/ }).click();
  await customResponse;
  await expect(selectedRange).toHaveAccessibleName('7 days');
  await expect(visits).toHaveText('1 visits');
  await expect(unique).toHaveText('0 unique');
  await expect(rows).toHaveCount(1);
  await expect(rows.getByRole('cell')).toHaveText([site.name, '1', '0']);

  await page.getByRole('button', { name: 'Dashboard', exact: true }).click();
  await expect(page.locator('#traffic-interval-all')).toBeChecked();
  await page.getByRole('button', { name: 'Statistics', exact: true }).click();
  await expect(selectedRange).toHaveAccessibleName('7 days');
  await expect(points).toHaveCount(14);
});

test('switching the global report range supersedes a pending preview', async ({ page }) => {
  const { owner } = await createDailyCountOwner();
  await openDashboard(page, config, owner);
  await page.getByRole('button', { name: 'Statistics', exact: true }).click();
  const range = reportDateRange(page);
  const points = page.locator(reportChartSelector).getByRole('img').locator('circle');
  const status = page.locator('#all-sites-traffic-status');
  await expect(points).toHaveCount(60);

  let releaseResponse = () => {};
  const responseGate = new Promise(resolve => { releaseResponse = () => resolve(undefined); });
  const sevenDayRequest = /\/api\/reports\/traffic\/portfolio\?.*\bdays=7\b/;
  await page.route(sevenDayRequest, async route => {
    await responseGate;
    await route.continue();
  });
  try {
    const requestPromise = page.waitForRequest(sevenDayRequest);
    await range.getByText('7 days', { exact: true }).click();
    const request = await requestPromise;
    await expect(status).toHaveText('Loading report…');
    await expect(page.locator('#all-sites-visit-count')).toBeHidden();

    const cancelled = page.waitForEvent('requestfailed', { predicate: candidate => candidate === request });
    await range.getByText('1 day', { exact: true }).click();
    await cancelled;
    await expect(points).toHaveCount(2);
    await expect(status).toBeHidden();
  } finally {
    releaseResponse();
    await page.unrouteAll({ behavior: 'wait' });
  }
});

for (const profile of ['aggregate', 'mixed']) {
  test(`${profile} report graphs recorded Visits and Unique with labeled axes`, async ({ page }) => {
    const { owner, cookie, site } = await createDailyCountOwner();
    await countRequest(site);
    if (profile === 'mixed') {
      const detailed = await createTestSite(config, cookie, {
        name: 'Detailed traffic', allowedOrigin: buildUniqueOrigin('trend-detailed'), ownerEmail: owner.email
      });
      await collectVisit(config, detailed, { url: `${detailed.allowed_origin}/`, visitorId: randomUUID() });
    }
    const report = await fetchPortfolioTrafficReport(config, cookie, undefined);
    await openDashboard(page, config, owner, { localStorage: { loopaware_public_theme: 'dark' } });
    await page.locator('#header-statistics-button').click();
    const chart = page.locator(reportChartSelector);
    const graph = chart.getByRole('img');
    await expect(graph).toBeVisible();
    await expect(graph.locator('text').filter({ hasText: /^Visits \/ visitors$/ })).toBeVisible();
    await expect(graph.locator('text').filter({ hasText: /^Date \(UTC\)$/ })).toBeVisible();
    await expect(graph.locator('circle')).toHaveCount(report.trend.length * 2);
    await expect(graph.locator('circle').nth(report.trend.length - 1)).toHaveAttribute('aria-label', `${report.trend.at(-1).date}: ${report.visit_count} visits`);
    await expect(graph.locator('circle').last()).toHaveAttribute('aria-label', `${report.trend.at(-1).date}: ${report.trend.at(-1).unique_visitors} unique visitors`);
    await expect(chart.locator(':scope > .d-flex')).toHaveText(/Visits.*Unique/);
    await expect(page.locator('#all-sites-unique-visitor-count')).toHaveText(`${profile === 'mixed' ? 1 : 0} unique`);
    const aggregateRow = page.locator('#all-sites-traffic-sites-table-body tr').filter({ hasText: 'Daily counts' });
    await expect(aggregateRow.locator('td').last()).toHaveText('0');
    if (profile === 'mixed') {
      await expect(page.locator('#all-sites-traffic-sites-table-body tr').filter({ hasText: 'Detailed traffic' }).locator('td').last()).toHaveText('1');
    }
    await captureLocatorScreenshot(chart, ensureScreenshotDirectory('dashboard-I064'), `${profile}-report`);
    await page.setViewportSize({ width: 390, height: 844 });
    await expect(graph).toBeVisible();
    expect((await graph.boundingBox()).width).toBeLessThanOrEqual(390);
  });
}

test('single-day aggregate traffic has a visible point and UTC date axis', async ({ page }) => {
  const { owner, site } = await createDailyCountOwner();
  await countRequest(site);
  await openDashboard(page, config, owner);
  await page.locator('#dashboard-section-tab-traffic').click();
  const graph = page.locator('#traffic-trend-chart').getByRole('img');
  await expect(graph).toBeVisible();
  await expect(graph.locator('circle')).toHaveCount(1);
  await expect(graph.locator('circle')).toHaveAttribute('aria-label', /: 1 requests$/);
  await expect(graph).toContainText('Date (UTC)');
  await expect(graph).toContainText('Requests');
});

test('zero-request report retains labeled axes and zero data points', async ({ page }) => {
  const { owner } = await createDailyCountOwner();
  await openDashboard(page, config, owner);
  await page.locator('#header-statistics-button').click();
  const graph = page.locator(reportChartSelector).getByRole('img');
  await expect(graph).toBeVisible();
  await expect(graph.locator('circle')).toHaveCount(60);
  await expect(graph.locator('circle').first()).toHaveAttribute('aria-label', /: 0 visits$/);
  await expect(graph.locator('text').filter({ hasText: /^0$/ })).toBeVisible();
  await expect(graph).toContainText('Date (UTC)');
});

test('request trend positions sparse dates by elapsed UTC time', async ({ page }) => {
  const { owner, cookie } = await createDailyCountOwner();
  const report = await fetchPortfolioTrafficReport(config, cookie, undefined);
  const trend = ['2026-11-01', '2026-11-02', '2026-11-10'].map((date, index) => ({
    date, page_views: index + 1, unique_visitors: 0
  }));
  await page.route(/\/api\/reports\/traffic\/portfolio(?:\?|$)/, route => route.fulfill({
    json: { ...report, visit_count: 6, unique_visitor_count: 0, trend, sites: report.sites.map(site => ({ ...site, visit_count: 6, unique_visitor_count: 0 })) }
  }));
  await openDashboard(page, config, owner);
  await page.locator('#header-statistics-button').click();
  const graph = page.locator(reportChartSelector).getByRole('img');
  await expect(graph.locator('circle')).toHaveCount(6);
  const positions = await graph.locator('circle').evaluateAll(markers => markers.slice(0, 3).map(marker => Number(marker.getAttribute('cx'))));
  expect((positions[1] - positions[0]) / (positions[2] - positions[0])).toBeCloseTo(1 / 9, 2);
  await expect(graph).toHaveAttribute('aria-label', /Date \(UTC\) 2026-11-01 to 2026-11-10/);
});
