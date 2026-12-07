// @ts-check
import { test, expect } from '@playwright/test';

const resourcePages = [
  {
    path: '/resources/',
    canonical: 'https://loopaware.mprlab.com/resources/',
    title: 'LoopAware Resources',
    dateModified: '2026-12-07',
  },
  {
    path: '/resources/feedback-widget/',
    canonical: 'https://loopaware.mprlab.com/resources/feedback-widget/',
    title: 'Feedback Widget for Websites',
  },
  {
    path: '/resources/subscriber-capture/',
    canonical: 'https://loopaware.mprlab.com/resources/subscriber-capture/',
    title: 'Email Subscriber Capture for Product Sites',
  },
  {
    path: '/resources/privacy-first-analytics/',
    canonical: 'https://loopaware.mprlab.com/resources/privacy-first-analytics/',
    title: 'Privacy-First Website Analytics',
  },
  {
    path: '/resources/la-sentry-monitoring/',
    canonical: 'https://loopaware.mprlab.com/resources/la-sentry-monitoring/',
    title: 'LA Sentry Error Monitoring',
  },
  {
    path: '/resources/self-hosted-feedback/',
    canonical: 'https://loopaware.mprlab.com/resources/self-hosted-feedback/',
    title: 'Self-Hosted Feedback and Analytics',
  },
  {
    path: '/resources/saas-feedback/',
    canonical: 'https://loopaware.mprlab.com/resources/saas-feedback/',
    title: 'SaaS Feedback and Product Signal Dashboard',
  },
  {
    path: '/resources/agency-client-sites/',
    canonical: 'https://loopaware.mprlab.com/resources/agency-client-sites/',
    title: 'Feedback and Analytics for Agency Client Sites',
  },
  {
    path: '/resources/lightweight-analytics/',
    canonical: 'https://loopaware.mprlab.com/resources/lightweight-analytics/',
    title: 'Lightweight Analytics Pixel',
  },
  {
    path: '/resources/mobile-app-feedback/',
    canonical: 'https://loopaware.mprlab.com/resources/mobile-app-feedback/',
    title: 'React Native Feedback Button for Apps',
  },
  {
    path: '/resources/uptime-monitoring/',
    canonical: 'https://loopaware.mprlab.com/resources/uptime-monitoring/',
    title: 'Website Uptime Monitoring for Small Sites',
  },
  {
    path: '/resources/traffic-report-emails/',
    canonical: 'https://loopaware.mprlab.com/resources/traffic-report-emails/',
    title: 'Website Traffic Report Emails for Teams',
  },
  {
    path: '/resources/server-side-error-capture/',
    canonical: 'https://loopaware.mprlab.com/resources/server-side-error-capture/',
    title: 'Server-Side Error Monitoring for Go and Python',
  },
  {
    path: '/resources/multi-origin-feedback/',
    canonical: 'https://loopaware.mprlab.com/resources/multi-origin-feedback/',
    title: 'Multi-Origin Feedback Setup',
  },
  {
    path: '/resources/widget-appearance-controls/',
    canonical: 'https://loopaware.mprlab.com/resources/widget-appearance-controls/',
    title: 'Widget Appearance Controls',
  },
  {
    path: '/resources/sentiment-only-feedback/',
    canonical: 'https://loopaware.mprlab.com/resources/sentiment-only-feedback/',
    title: 'Sentiment-Only Feedback Collection',
  },
  {
    path: '/resources/feedback-source-context/',
    canonical: 'https://loopaware.mprlab.com/resources/feedback-source-context/',
    title: 'Feedback Source Page Context',
  },
  {
    path: '/resources/subscriber-confirmation-flow/',
    canonical: 'https://loopaware.mprlab.com/resources/subscriber-confirmation-flow/',
    title: 'Subscriber Confirmation Flow',
  },
  {
    path: '/resources/subscriber-csv-export/',
    canonical: 'https://loopaware.mprlab.com/resources/subscriber-csv-export/',
    title: 'Subscriber CSV Export',
  },
  {
    path: '/resources/inline-subscribe-forms/',
    canonical: 'https://loopaware.mprlab.com/resources/inline-subscribe-forms/',
    title: 'Inline Subscribe Forms',
  },
  {
    path: '/resources/traffic-csv-export/',
    canonical: 'https://loopaware.mprlab.com/resources/traffic-csv-export/',
    title: 'Traffic CSV Export',
  },
  {
    path: '/resources/top-pages-reporting/',
    canonical: 'https://loopaware.mprlab.com/resources/top-pages-reporting/',
    title: 'Top Pages Reporting',
  },
  {
    path: '/resources/traffic-attribution-breakdown/',
    canonical: 'https://loopaware.mprlab.com/resources/traffic-attribution-breakdown/',
    title: 'Traffic Attribution Breakdown',
  },
  {
    path: '/resources/visitor-device-breakdown/',
    canonical: 'https://loopaware.mprlab.com/resources/visitor-device-breakdown/',
    title: 'Visitor Device Breakdown',
  },
  {
    path: '/resources/visitor-location-signals/',
    canonical: 'https://loopaware.mprlab.com/resources/visitor-location-signals/',
    title: 'Visitor Location Signals',
    dateModified: '2026-12-07',
  },
  {
    path: '/resources/bot-filtered-analytics/',
    canonical: 'https://loopaware.mprlab.com/resources/bot-filtered-analytics/',
    title: 'Bot-Filtered Website Analytics',
  },
  {
    path: '/resources/no-javascript-traffic-pixel/',
    canonical: 'https://loopaware.mprlab.com/resources/no-javascript-traffic-pixel/',
    title: 'No-JavaScript Traffic Pixel',
  },
  {
    path: '/resources/portfolio-traffic-reports/',
    canonical: 'https://loopaware.mprlab.com/resources/portfolio-traffic-reports/',
    title: 'Portfolio Traffic Reports',
  },
  {
    path: '/resources/team-member-site-access/',
    canonical: 'https://loopaware.mprlab.com/resources/team-member-site-access/',
    title: 'Team Member Site Access',
  },
  {
    path: '/resources/owner-admin-site-management/',
    canonical: 'https://loopaware.mprlab.com/resources/owner-admin-site-management/',
    title: 'Owner and Admin Site Management',
  },
  {
    path: '/resources/favicon-refresh-notifications/',
    canonical: 'https://loopaware.mprlab.com/resources/favicon-refresh-notifications/',
    title: 'Favicon Refresh Notifications',
  },
  {
    path: '/resources/browser-error-capture/',
    canonical: 'https://loopaware.mprlab.com/resources/browser-error-capture/',
    title: 'Browser Error Capture',
  },
  {
    path: '/resources/sentry-issue-triage/',
    canonical: 'https://loopaware.mprlab.com/resources/sentry-issue-triage/',
    title: 'LA Sentry Issue Triage',
  },
];

test('root landing page is indexable and links the resource hub', async ({ request }) => {
  const response = await request.get('/');
  expect(response.status()).toBe(200);

  const html = await response.text();
  expect(html).toContain('Feedback, analytics, and LA Sentry monitoring');
  expect(html).toContain('<meta name="robots" content="index,follow,max-image-preview:large" />');
  expect(html).toContain('<link rel="canonical" href="https://loopaware.mprlab.com/" />');
  expect(html).toContain('<meta property="og:url" content="https://loopaware.mprlab.com/" />');
  expect(html).toContain('href="/resources/"');
  expect(html).toContain('"@type": "SoftwareApplication"');
  expect(html).not.toContain('<meta name="robots" content="noindex');
});

test('login page exposes canonical SEO metadata', async ({ request }) => {
  const response = await request.get('/login');
  expect(response.status()).toBe(200);

  const html = await response.text();
  expect(html).toContain('Feedback, analytics, and LA Sentry monitoring');
  expect(html).toContain('<meta name="description" content="Collect feedback, grow your email list, understand site traffic, and catch developer errors from one dashboard. LoopAware helps teams turn customer signals into faster product decisions." />');
  expect(html).toContain('<h3 class="h5 fw-bold">LA Sentry</h3>');
  expect(html).toContain('src=".../la-sentry.js?site_id=YOUR_SITE_ID"');
  expect(html).toContain('<link rel="canonical" href="https://loopaware.mprlab.com/" />');
  expect(html).toContain('<meta property="og:url" content="https://loopaware.mprlab.com/" />');
  expect(html).toContain('<meta name="twitter:card" content="summary_large_image" />');
  expect(html).toContain('href="/resources/"');
  expect(html).not.toContain('<a slot="nav-right"');
  expect(html).toContain('"@type": "SoftwareApplication"');
});

test('pricing page exposes pricing metadata and faq schema', async ({ request }) => {
  const response = await request.get('/pricing');
  expect(response.status()).toBe(200);

  const html = await response.text();
  expect(html).toContain('<link rel="canonical" href="https://loopaware.mprlab.com/pricing/" />');
  expect(html).toContain('LoopAware Pricing | Free, Pro, and Business plans');
  expect(html).toContain('"@type": "FAQPage"');
  expect(html).not.toContain('<a slot="nav-right"');
  expect(html).toContain('"name": "Pro"');
  expect(html).toContain('"price": "39"');
  expect(html).toContain('unconditional full refund within 14 calendar days');
  expect(html).toContain('href="/terms/#refund-policy"');
});

test('terms page publishes the unconditional 14-day refund policy', async ({ request }) => {
  const response = await request.get('/terms');
  expect(response.status()).toBe(200);

  const html = await response.text();
  expect(html).toContain('id="refund-policy"');
  expect(html).toContain('Each charge from LoopAware');
  expect(html).toContain('unconditional full refund');
  expect(html).toContain('within 14 calendar days of the charge');
  expect(html).toContain('You do not need to provide a reason.');
});

test('robots and sitemap publish the public crawl surface', async ({ request }) => {
  const robotsResponse = await request.get('/robots.txt');
  expect(robotsResponse.status()).toBe(200);
  const robots = await robotsResponse.text();
  expect(robots).toContain('Allow: /');
  expect(robots).toContain('Allow: /pricing/');
  expect(robots).toContain('Allow: /resources/');
  expect(robots).toContain('Disallow: /app/');
  expect(robots).toContain('Sitemap: https://loopaware.mprlab.com/sitemap.xml');

  const sitemapResponse = await request.get('/sitemap.xml');
  expect(sitemapResponse.status()).toBe(200);
  const sitemap = await sitemapResponse.text();
  expect(sitemap).toContain('<loc>https://loopaware.mprlab.com/</loc>');
  expect(sitemap).toContain('<loc>https://loopaware.mprlab.com/pricing/</loc>');
  expect(sitemap).toContain('<lastmod>2026-07-06</lastmod>');
  expect(sitemap).not.toContain('<loc>https://loopaware.mprlab.com/login</loc>');
  expect(sitemap).not.toContain('<changefreq>');
  expect(sitemap).not.toContain('<priority>');
  for (const page of resourcePages) {
    expect(sitemap).toContain(`<loc>${page.canonical}</loc>`);
  }

  const sitemapUrls = [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map((match) => match[1]);
  for (const sitemapUrl of sitemapUrls) {
    const directResponse = await request.get(new URL(sitemapUrl).pathname, { maxRedirects: 0 });
    expect(directResponse.status()).toBe(200);
  }
});

test('resource pages are crawlable and internally linked', async ({ request }) => {
  for (const page of resourcePages) {
    const response = await request.get(page.path);
    expect(response.status()).toBe(200);

    const html = await response.text();
    expect(html).toContain(page.title);
    expect(html).toContain('<meta name="robots" content="index,follow,max-image-preview:large" />');
    expect(html).toContain(`<link rel="canonical" href="${page.canonical}" />`);
    expect(html).toContain('class="landing-body resource-body d-flex flex-column min-vh-100 bg-body text-body"');
    expect(html).toContain('<mpr-header data-config-url="/config-ui.yaml"');
    expect(html).toContain('<main class="flex-grow-1">');
    expect(html).toContain(`"dateModified": "${page.dateModified ?? '2026-07-06'}"`);
    expect(html).toContain('"@type": "BreadcrumbList"');
    expect(html).toContain('<mpr-footer id="resource-footer" class="mt-auto" sticky="false"');
    expect(html).toContain('horizontal-links=\'{&quot;alignment&quot;:&quot;left&quot;,&quot;links&quot;:[{&quot;label&quot;:&quot;Terms of Service&quot;,&quot;href&quot;:&quot;/terms/&quot;},{&quot;label&quot;:&quot;Resources&quot;,&quot;href&quot;:&quot;/resources/&quot;},{&quot;label&quot;:&quot;Pricing&quot;,&quot;href&quot;:&quot;/pricing/&quot;}]}\'');
    expect(html).not.toContain('<a slot="nav-right"');
    expect(html).toContain('theme-control=\'{"kind":"switch","choices":{"off":"light","on":"dark"}}\'');
    expect(html).toContain('"storageKey":"loopaware_public_theme"');
    expect(html).not.toContain('/resources/public-theme.js');
    expect(html).toContain('<script src="/header-auth.js"></script>');
    expect(html).toContain('LoopAware');
    expect(html).not.toContain('class="resource-header"');
    expect(html).not.toContain('class="resource-footer"');
    expect(html).not.toContain('<meta name="robots" content="noindex');
    if (page.path === '/resources/') {
      expect(html).toContain('How to use these guides');
    } else {
      expect(html).toContain('Implementation checklist');
      expect(html).toContain('Common questions');
      expect(html).toContain('"@type": "FAQPage"');
    }
    if (page.path === '/resources/visitor-location-signals/') {
      expect(html).toMatch(/\/api\/sites\/:id\/(?:<wbr>)?visits\/locations/);
      expect(html).toContain('Browser time zone and language add context alongside the map.');
    }
  }
});

test('resource index links every focused resource page', async ({ request }) => {
  const response = await request.get('/resources/');
  expect(response.status()).toBe(200);

  const html = await response.text();
  for (const page of resourcePages.filter((resourcePage) => resourcePage.path !== '/resources/')) {
    expect(html).toContain(`href="${page.path}"`);
  }
});

test('no-javascript traffic pixel resource uses the real visit endpoint', async ({ request }) => {
  const response = await request.get('/resources/no-javascript-traffic-pixel/');
  expect(response.status()).toBe(200);

  const html = await response.text();
  expect(html).toContain('https://loopaware.mprlab.com/public/visits?site_id=YOUR_SITE_ID&amp;amp;url=https%3A%2F%2Fexample.com%2F');
  expect(html).not.toContain('/public/visits/pixel');
  expect(html).not.toContain('src="/public/visits');
});

test('inline subscribe forms resource uses the hosted subscribe script', async ({ request }) => {
  const response = await request.get('/resources/inline-subscribe-forms/');
  expect(response.status()).toBe(200);

  const html = await response.text();
  expect(html).toContain('https://loopaware.mprlab.com/subscribe.js?site_id=YOUR_SITE_ID&amp;amp;mode=inline');
  expect(html).not.toContain('src="/subscribe.js"');
  expect(html).not.toContain('data-site-id="..."');
});

test('private and token pages opt out of indexing', async ({ request }) => {
  const dashboardHtml = await (await request.get('/app')).text();
  const confirmHtml = await (await request.get('/subscriptions/confirm')).text();
  const unsubscribeHtml = await (await request.get('/subscriptions/unsubscribe')).text();
  const demoHtml = await (await request.get('/subscribe-demo')).text();

  expect(dashboardHtml).toContain('<meta name="robots" content="noindex,nofollow,noarchive" />');
  expect(confirmHtml).toContain('<meta name="robots" content="noindex,nofollow,noarchive" />');
  expect(unsubscribeHtml).toContain('<meta name="robots" content="noindex,nofollow,noarchive" />');
  expect(demoHtml).toContain('<meta name="robots" content="noindex,nofollow,noarchive" />');
});

test('web manifest and icons are available for crawlers and devices', async ({ request }) => {
  const manifestResponse = await request.get('/site.webmanifest');
  expect(manifestResponse.status()).toBe(200);
  const manifest = await manifestResponse.text();
  expect(manifest).toContain('"name": "LoopAware"');
  expect(manifest).toContain('"/loopaware-logo-512x512.png"');

  const iconResponse = await request.get('/loopaware-logo-512x512.png');
  expect(iconResponse.status()).toBe(200);
  expect(iconResponse.headers()['content-type']).toContain('image/png');
});


test('privacy page discloses retained feedback network metadata separately from aggregate counts', async ({ page }) => {
  await page.goto('/privacy/', { waitUntil: 'domcontentloaded' });
  await expect(page.locator('main')).toContainText('LoopAware stores the sender’s IP address and User-Agent with each feedback submission.');
  await expect(page.locator('main')).toContainText('The User-Agent contains browser and device information.');
  await expect(page.locator('main')).toContainText('These fields follow the same retention and deletion policy as the feedback message.');
});
