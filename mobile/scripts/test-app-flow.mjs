// @ts-check
/// <reference types="node" />

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { createServer } from "node:http";
import { createRequire } from "node:module";
import { resolve, dirname } from "node:path";
import { Script } from "node:vm";
import React from "react";
import { act, create } from "react-test-renderer";
import ts from "@typescript/typescript6";

globalThis.IS_REACT_ACT_ENVIRONMENT = true;
const require = createRequire(import.meta.url);
let scenarioCount = 0;
const mobileRoot = resolve(import.meta.dirname, "..");
const account = { email: "owner@example.com", name: "Operator", role: "admin" };
const site = {
  id: "aggregate-site", name: "Aggregate site", traffic_profile: "aggregate", access_role: "admin",
  allowed_origin: "https://example.com", favicon_url: "", unique_visitor_count: null, visit_count: 12,
};
/** @typedef {{ date: string, page_views: number, unique_visitors: number | null }} TrendPoint */
const trendPoints = [
  { date: "2026-10-19", page_views: 13, unique_visitors: 3 },
  { date: "2026-10-20", page_views: 0, unique_visitors: 0 },
  { date: "2026-10-21", page_views: 7, unique_visitors: 5 },
  { date: "2026-10-22", page_views: 0, unique_visitors: 0 },
];
/** @typedef {import("../src/types").LocationRow} LocationRow */
/** @typedef {import("../src/types").LocationPoint} LocationPoint */
/** @typedef {Partial<Omit<import("../src/types").LocationDistribution, "site_id" | "interval">>} LocationReportFixture */

/** @param {Pick<LocationPoint, "label" | "country" | "region" | "latitude" | "longitude" | "visit_count" | "unique_visitor_count"> & Partial<Pick<LocationPoint, "areas">>} point @returns {LocationPoint} */
function edgePoint({ areas, ...values }) {
  return { ...values, source: "edge_geo", signal: "cloudflare", city: values.label, confidence: 95,
    source_counts: [{ source: "edge_geo", visit_count: values.visit_count }],
    areas: areas ?? (values.country ? [{ country: values.country, region: values.region }] : []),
  };
}

/** @param {Pick<LocationRow, "label" | "country" | "region" | "visit_count" | "unique_visitor_count"> & Partial<Pick<LocationRow, "signal" | "latitude" | "longitude">> & { source: LocationRow["source_counts"][number]["source"] }} values @returns {LocationRow} */
function locationRow(values) {
  return { signal: "", city: "", latitude: 0, longitude: 0, confidence: 0, ...values,
    source_counts: [{ source: values.source, visit_count: values.visit_count }] };
}

/** @param {LocationPoint} point @param {string} label @returns {LocationRow} */
function regionForPoint(point, label) {
  const { areas, ...evidence } = point;
  return { ...evidence, label, city: "", latitude: 0, longitude: 0, confidence: 0 };
}

const locationPoints = [
  edgePoint({ label: "Los Angeles", country: "US", region: "California", latitude: 34.0522, longitude: -118.2437, visit_count: 12, unique_visitor_count: 8 }),
  edgePoint({ label: "London & <West>", country: "GB", region: "England", latitude: 51.5072, longitude: -0.1276, visit_count: 20, unique_visitor_count: 2 }),
  edgePoint({ label: "12345678901234🌍long", country: "JP", region: "Tokyo", latitude: 35.68, longitude: 139.65, visit_count: 4, unique_visitor_count: 1 }),
];
const sharedLocationReport = JSON.parse(readFileSync(resolve(mobileRoot, "..", "tests", "fixtures", "location-rollup.json"), "utf8"));

// FileReader is a native I/O boundary. Keep the real API requests and image state under test.
class ProtocolFileReader {
  /** @type {string | null} */ result = null;
  /** @type {Error | null} */ error = null;
  /** @type {(() => void) | null} */ onload = null;
  /** @type {(() => void) | null} */ onerror = null;
  aborted = false;
  /** @param {"none" | "callback" | "throw"} [failure] */
  constructor(failure = "none") { this.failure = failure; }
  /** @param {Blob} blob */
  readAsDataURL(blob) {
    if (this.failure === "throw") throw new Error("controlled-synchronous-reader-failure");
    if (this.failure === "callback") { this.error = new Error("controlled-image-conversion-failure"); this.onerror?.(); return; }
    void blob.arrayBuffer().then(bytes => {
      if (this.aborted) return;
      this.result = `data:${blob.type};base64,${Buffer.from(bytes).toString("base64")}`;
      this.onload?.();
    }, error => { this.error = error; this.onerror?.(); });
  }
  abort() { this.aborted = true; }
}

const usOnly = { country: "US", region: "" };
const california = { country: "US", region: "California" };
await scenario("mobile Locations follows counted point areas, API ties and unresolved country context", {
  initialSession: true, trafficProfile: "detailed", locationReport: {
    locations: [
      { ...locationRow({ label: "Country unresolved", source: "unknown", signal: "edge_country_unresolved", country: "", region: "", visit_count: 4, unique_visitor_count: 3 }), source_counts: [{ source: "edge_geo", visit_count: 4 }] },
      locationRow({ label: "United States", ...usOnly, source: "edge_geo", visit_count: 3, unique_visitor_count: 2 }),
      { ...locationRow({ label: "California, United States", ...california, source: "ip_geo", visit_count: 3, unique_visitor_count: 2 }), source: "mixed_geo", source_counts: [{ source: "edge_geo", visit_count: 1 }, { source: "ip_geo", visit_count: 2 }] },
      locationRow({ label: "Unknown location", source: "unknown", signal: "missing_signal", country: "", region: "", visit_count: 1, unique_visitor_count: 0 }),
    ],
    country_totals: [{ country: "US", label: "United States", visit_count: 6, unique_visitor_count: 3 }],
    points: [
      edgePoint({ label: "Berkeley", ...california, latitude: 37.8715, longitude: -122.273, visit_count: 3, unique_visitor_count: 2, areas: [usOnly, california] }),
      edgePoint({ label: "Oakland", ...usOnly, latitude: 37.8044, longitude: -122.2712, visit_count: 1, unique_visitor_count: 1, areas: [california] }),
      edgePoint({ label: "Edge coordinates", country: "", region: "", latitude: 43.6532, longitude: -79.3832, visit_count: 4, unique_visitor_count: 3 }),
    ],
    uses_ip_geolocation: true,
  },
}, async app => {
  await app.press("Traffic");
  const country = "Select United States location";
  const region = "Select California, United States location";
  const unresolved = "Select Country unresolved";
  const missing = "Select Unknown location";
  const sharedPoint = "Show Berkeley on map";
  const refinesCountry = "Show Oakland on map";
  const unresolvedPoint = "Show Edge coordinates on map";
  const rows = [country, region, unresolved, missing];
  const rowOrder = app.buttonLabels().filter(label => rows.includes(label));
  const choices = [...rows, sharedPoint, refinesCountry, unresolvedPoint];
  const selections = [];
  for (const label of [country, region, sharedPoint, refinesCountry, unresolvedPoint, unresolved]) {
    await app.press(label);
    selections.push(choices.filter(choice => app.selected(choice)));
  }
  const unresolvedDetail = app.buttonText(unresolved);
  await app.press(missing);
  assert.deepEqual({ rowOrder, selections, unresolvedDetail, missingDetail: app.buttonText(missing), markers: app.mapMarkerSizes().length }, {
    rowOrder: rows,
    selections: [[country, sharedPoint], [region, sharedPoint], [country, sharedPoint], [region, refinesCountry], [unresolvedPoint], [unresolved]],
    unresolvedDetail: "Country unresolved 3 4 Trusted edge coordinates with an unresolved country.",
    missingDetail: "Unknown location 0 1 No geographic information was available.",
    markers: 3,
  });
});

await scenario("mobile Locations uses all country counts and selects trusted and IP-estimated points within a merged region", {
  initialSession: true, trafficProfile: "detailed", locationReport: { limit: 1, ...sharedLocationReport },
}, async app => {
  await app.press("Traffic");
  const map = app.locationMap();
  assert(map, "The complete country and point totals should render a map");
  assert.match(map.svg, /data-location-country="US" data-visit-count="5" data-unique-visitor-count="2"/);
  assert.match(map.svg, /data-location-country="CA" data-visit-count="1" data-unique-visitor-count="1"/);
  assert.equal(app.mapMarkerSizes().length, 3);
  assert.match(app.text(), /California, United States\s+2 edge views · 2 IP-estimated views\s+2\s+4/);
  assert.match(app.text(), /United States\s+2\s+5/);
  assert.match(app.text(), /Canada\s+1\s+1/);
  assert.match(app.text(), /Bubble size shows unique visitors at trusted edge locations and IP-estimated cities\. Cities from IP addresses are estimates\./);
  assert.match(app.text(), /IP geolocation by DB-IP/);
  await app.press("Show San Francisco, California on map");
  assert(app.selected("Show San Francisco, California on map"));
  assert(app.expanded("Select California, United States location"));
  assert.match(app.buttonText("Select California, United States location"), /San Francisco, California · edge confidence 95/);
  assert.equal(app.selected("Show Los Angeles, California on map"), false);
  await app.press("Show Mountain View, California on map");
  assert(app.selected("Show Mountain View, California on map"));
  assert.match(app.buttonText("Select California, United States location"), /Mountain View, California · IP estimate/);
  assert.doesNotMatch(app.buttonText("Select California, United States location"), /confidence/);
  await app.press("Select California, United States location");
  await app.press("Select California, United States location");
  assert(app.selected("Show Mountain View, California on map"), "A selected area highlights its highest-ranked point");
});

await scenario("mobile Locations describes a point shared by edge and IP evidence", {
  initialSession: true, trafficProfile: "detailed", locationReport: {
    ...sharedLocationReport,
    points: [{ ...sharedLocationReport.points[1], source: "mixed_geo", signal: "https://db-ip.com",
      source_counts: [{ source: "edge_geo", visit_count: 1 }, { source: "ip_geo", visit_count: 2 }] }],
  },
}, async app => {
  await app.press("Traffic");
  await app.press("Show Los Angeles, California on map");
  assert.match(app.buttonText("Select California, United States location"), /Los Angeles, California · edge and IP estimate · edge confidence 95/);
});

const moscowPoint = edgePoint({ label: "Moscow", country: "RU", region: "Moscow", latitude: 55.75, longitude: 37.62, visit_count: 3, unique_visitor_count: 3 });
const losAngelesPoint = edgePoint({ ...locationPoints[0], visit_count: 37, unique_visitor_count: 23 });
const londonPoint = edgePoint({ ...locationPoints[1], label: "London", visit_count: 8, unique_visitor_count: 3 });
await scenario("mobile Locations ranks regional rows and expands details from map or row selection", {
  initialSession: true, trafficProfile: "detailed", locationReport: {
    locations: [
      regionForPoint(moscowPoint, "Moscow, Russia"),
      regionForPoint(losAngelesPoint, "California, United States"),
      regionForPoint(londonPoint, "England, United Kingdom"),
      locationRow({ label: "Unknown location", source: "unknown", signal: "timezone_unknown", region: "", country: "", visit_count: 16, unique_visitor_count: 16 }),
    ],
    points: [moscowPoint, losAngelesPoint, londonPoint],
  },
}, async app => {
  await app.press("Traffic");
  assert(app.locationMap()?.uri.startsWith("data:image/svg+xml;base64,"));
  assert(app.buttonLabels().includes("Show Los Angeles on map"));
  assert(app.buttonLabels().includes("Show Moscow on map"));
  assert(!app.buttonLabels().includes("Show Unknown location on map"));
  assert.match(app.text(), /Location\s+Unique visitors\s+Page views\s+California, United States\s+37 edge views\s+23\s+37\s+England, United Kingdom\s+8 edge views\s+3\s+8\s+Moscow, Russia\s+3 edge views\s+3\s+3\s+Unknown location\s+16\s+16/);
  assert.doesNotMatch(app.locationMap()?.svg ?? "", /traffic-map__bubble-label/);
  assert.doesNotMatch(app.text(), /edge confidence/);

  await app.press("Show Moscow on map");
  assert(app.selected("Select Moscow, Russia location"));
  assert.match(app.buttonText("Select Moscow, Russia location"), /Moscow, Russia 3 edge views 3 3 Moscow · edge confidence 95/);
  assert.match(app.locationMap()?.svg ?? "", /class="traffic-map__bubble-label"[^>]*>Moscow<\/text>/);

  await app.press("Select England, United Kingdom location");
  assert(app.selected("Show London on map"));
  assert.equal(app.selected("Show Moscow on map"), false);
  assert.doesNotMatch(app.buttonText("Select Moscow, Russia location"), /confidence/);
  assert.match(app.buttonText("Select England, United Kingdom location"), /England, United Kingdom 8 edge views 3 8 London · edge confidence 95/);
  assert.equal((app.locationMap()?.svg.match(/class="traffic-map__bubble-label"/g) ?? []).length, 1);

  await app.press("Select Unknown location");
  assert.match(app.buttonText("Select Unknown location"), /Unknown location 16 16 Unrecognized browser time zone/);
  assert.doesNotMatch(app.locationMap()?.svg ?? "", /traffic-map__bubble-label/);
  await app.press("Select Unknown location");
  assert.equal(app.expanded("Select Unknown location"), false);
  assert.doesNotMatch(app.buttonText("Select Unknown location"), /time zone/);
});

const browserLanguage = locationRow({ label: "United States", source: "locale", signal: "US", country: "US", region: "", visit_count: 12, unique_visitor_count: 8 });
for (const platform of /** @type {const} */ (["ios", "android"])) await scenario(`trusted country totals and points are geographic and context stays in the list on ${platform}`, {
  initialSession: true, trafficProfile: "detailed", platform, locationReport: {
    locations: [
      browserLanguage,
      locationRow({ label: "London", source: "timezone", signal: "Europe/London", country: "GB", region: "", latitude: 51.5, longitude: -0.1, visit_count: 3, unique_visitor_count: 2 }),
      locationRow({ label: "United States", source: "edge_geo", country: "US", region: "", visit_count: 12, unique_visitor_count: 8 }),
      regionForPoint(locationPoints[0], "California, United States"),
      locationRow({ label: "New York, United States", source: "edge_geo", country: "US", region: "New York", latitude: 40.7, longitude: -74, visit_count: 12, unique_visitor_count: 8 }),
    ],
    country_totals: [{ label: "United States", country: "US", visit_count: 36, unique_visitor_count: 8 }],
    points: [locationPoints[0], edgePoint({ label: "Edge coordinates", country: "", region: "", latitude: 35, longitude: -130, visit_count: 2, unique_visitor_count: 1 })],
  },
}, async app => {
  await app.press("Traffic");
  assert(!app.buttonLabels().includes("Show United States on map"));
  assert(app.buttonLabels().includes("Select United States location, browser language region"));
  assert.match(app.locationMap()?.svg ?? "", /data-location-country="US" data-visit-count="36" data-unique-visitor-count="8"/);
  assert.doesNotMatch(app.locationMap()?.svg ?? "", /data-location-country="GB"|<title>London|<title>New York/);
  assert.match(app.text(), /United States\s+Browser language region\s+8\s+12/);
  assert.match(app.text(), /Europe\/London\s+Browser time zone\s+2\s+3/);
  assert.match(app.text(), /New York, United States\s+12 edge views\s+8\s+12/);
  assert(app.buttonLabels().includes("Show Los Angeles on map"));
  assert(app.buttonLabels().includes("Show Edge coordinates on map"));
  assert(!app.buttonLabels().includes("Show London on map"));
  assert(!app.buttonLabels().includes("IP geolocation by DB-IP"));
  await app.press("Select Europe/London location, browser time zone");
  assert.match(app.text(), /Reported by the visitor’s browser/);
});

await scenario("browser language alone has counts without a map", {
  initialSession: true, trafficProfile: "detailed", locationReport: { locations: [browserLanguage] },
}, async app => {
  await app.press("Traffic");
  assert.equal(app.locationMap(), null);
  assert.match(app.text(), /United States\s+Browser language region\s+8\s+12/);
});

for (const platform of /** @type {const} */ (["ios", "android"])) await scenario(`IP-only totals shade countries by page views and list estimates on ${platform}`, {
  initialSession: true, trafficProfile: "detailed", platform, locationReport: {
    locations: [
      locationRow({ label: "California, United States", source: "ip_geo", signal: "https://db-ip.com", country: "US", region: "California", visit_count: 12, unique_visitor_count: 3 }),
      locationRow({ label: "Japan", source: "ip_geo", signal: "https://db-ip.com", country: "JP", region: "", visit_count: 3, unique_visitor_count: 3 }),
    ],
    country_totals: [
      { label: "United States", country: "US", visit_count: 12, unique_visitor_count: 3 },
      { label: "Japan", country: "JP", visit_count: 3, unique_visitor_count: 3 },
    ],
    uses_ip_geolocation: true,
  },
}, async app => {
  await app.press("Traffic");
  const map = app.locationMap();
  assert(map);
  assert.match(map.svg, /data-location-country="US" data-visit-count="12" data-unique-visitor-count="3"[^>]*fill-opacity="0.90"/);
  assert.match(map.svg, /data-location-country="JP" data-visit-count="3" data-unique-visitor-count="3"[^>]*fill-opacity="0.59"/);
  assert.equal(app.mapMarkerSizes().length, 0);
  assert.match(app.text(), /California, United States\s+12 IP-estimated views\s+3\s+12/);
  assert.match(app.text(), /Japan\s+3 IP-estimated views\s+3\s+3/);
  await app.press("Select California, United States location");
  assert.match(app.text(), /Region estimated from public IP/);
  assert.doesNotMatch(app.text(), /edge confidence/);
});

await scenario("country counts without an atlas outline and attribution survive the regional limit", {
  initialSession: true, trafficProfile: "detailed", locationReport: {
    limit: 1,
    locations: [browserLanguage],
    country_totals: [{ label: "Gibraltar", country: "GI", visit_count: 4, unique_visitor_count: 3 }],
    uses_ip_geolocation: true,
  },
}, async app => {
  await app.press("Traffic");
  assert.equal(app.locationMap(), null);
  assert.match(app.text(), /Country totals\s+Unique visitors\s+Page views\s+Gibraltar\s+3\s+4/);
  assert(app.accessibleLabels().includes("Gibraltar. 3 unique visitors, 4 page views"));
  assert.deepEqual(app.linkStyle("IP geolocation by DB-IP"), { fontSize: 10, minHeight: 44 });
  await app.press("IP geolocation by DB-IP");
  assert.deepEqual(app.openedURLs, ["https://db-ip.com"]);
});

const newYorkPoint = edgePoint({ label: "New York", country: "US", region: "New York", latitude: 40.71, longitude: -74.01, visit_count: 7, unique_visitor_count: 5 });
/** @type {LocationReportFixture} */
const responsiveReport = {
  locations: [
    locationRow({ label: "California, United States", source: "edge_geo", country: "US", region: "California", visit_count: 49, unique_visitor_count: 27 }),
    regionForPoint(newYorkPoint, "New York, United States"),
  ],
  points: [
    losAngelesPoint,
    edgePoint({ label: "San Francisco", country: "US", region: "California", latitude: 37.77, longitude: -122.42, visit_count: 12, unique_visitor_count: 8 }),
    newYorkPoint,
  ],
  country_totals: [{ label: "United States", country: "US", visit_count: 56, unique_visitor_count: 30 }],
};
/** @type {Array<[string, {width:number,height:number,scale:number,fontScale:number}, number, number]>} */
const responsiveViewports = [
  ["narrow iPhone", {width:320,height:568,scale:2,fontScale:1}, 258, 258],
  ["standard Android phone", {width:393,height:852,scale:3,fontScale:1}, 331, 331],
  ["tablet portrait with large text", {width:768,height:1024,scale:2,fontScale:1.5}, 706, 706],
  ["tablet landscape", {width:1194,height:834,scale:2,fontScale:1}, 1132, 720],
];
for (const [name, viewport, contentWidth, expectedWidth] of responsiveViewports) await scenario(`location map adapts to ${name}`, {
  initialSession: true, trafficProfile: "detailed", locationReport: responsiveReport,
  platform: name.includes("Android") ? "android" : "ios", fontScale: viewport.fontScale,
}, async app => {
  await app.press("Traffic");
  await app.layoutMap(contentWidth);
  assert.deepEqual(app.mapGeometry(), {width: expectedWidth, aspectRatio: 2.4, centered: true});
  assert.deepEqual(app.mapMarkerSizes(), [44, 44, 44]);
  assert(app.buttonLabels().includes("Select California, United States location"));
  await app.press("Select California, United States location");
  assert.match(app.text(), /California, United States\s+49 edge views\s+27\s+49\s+Los Angeles · edge confidence 95/);
  assert(app.selected("Show Los Angeles on map"));
  await app.press("Show New York on map");
  assert(app.selected("Select New York, United States location"));
  assert.match(app.text(), /New York, United States\s+7 edge views\s+5\s+7\s+New York · edge confidence 95/);
});
await scenario("a tap on overlapping map targets selects the nearest bubble", {
  initialSession: true, trafficProfile: "detailed", locationReport: responsiveReport,
}, async app => {
  await app.press("Traffic");
  await app.layoutMap(258);
  // Los Angeles is about 2.5 points right and 2.2 points below San Francisco at this scale.
  await app.press("Show San Francisco on map", "idle", { locationX: 24.5, locationY: 24.2 });
  assert(app.selected("Show Los Angeles on map"));
  assert(app.selected("Select California, United States location"));
  assert.match(app.buttonText("Select California, United States location"), /Los Angeles · edge confidence 95/);
});
await scenario("location map preserves selection across tablet rotation", {
  initialSession: true, trafficProfile: "detailed", locationReport: responsiveReport,
}, async app => {
  await app.press("Traffic");
  await app.layoutMap(706);
  await app.press("Select New York, United States location");
  await app.layoutMap(1132);
  assert.deepEqual(app.mapGeometry(), {width:720,aspectRatio:2.4,centered:true});
  assert(app.selected("Select New York, United States location"));
  await app.layoutMap(706);
  assert.deepEqual(app.mapGeometry(), {width:706,aspectRatio:2.4,centered:true});
  assert.match(app.text(), /New York, United States\s+7 edge views\s+5\s+7\s+New York · edge confidence 95/);
});

await scenario("invalid location metadata shows an API error without rendering the map", {
  initialSession: true, trafficProfile: "detailed", invalidLocationMetadata: true,
}, async app => {
  assert.match(app.text(), /Read locations: invalid location/);
  assert.equal(app.locationMap(), null);
});

for (const platform of /** @type {const} */ (['ios', 'android'])) await scenario(`location world map renders unique visitors and follows themes on ${platform}`, {
  initialSession: true, trafficProfile: 'detailed', platform, fontScale: 2, locationReport: {
    locations: [regionForPoint(locationPoints[0], "California, United States"), regionForPoint(locationPoints[1], "England, United Kingdom"), regionForPoint(locationPoints[2], "Tokyo, Japan")],
    points: locationPoints,
    country_totals: [
      { label: "United Kingdom", country: "GB", visit_count: 20, unique_visitor_count: 2 },
      { label: "United States", country: "US", visit_count: 12, unique_visitor_count: 8 },
      { label: "Japan", country: "JP", visit_count: 4, unique_visitor_count: 1 },
    ],
  },
}, async app => {
  await app.press('Traffic');
  const map = app.locationMap();
  assert(map);
  assert.match(map.uri, /^data:image\/svg\+xml;base64,/);
  assert.match(map.svg, /data-map-source="natural-earth-110m"/);
  assert.match(map.svg, /data-projection="equirectangular"/);
  await app.press("Select England, United Kingdom location");
  assert.match(app.locationMap()?.svg ?? "", /class="traffic-map__bubble-label"[^>]*>London &amp; &lt;West&gt;<\/text>/);
  assert.match(map.svg, /cx="162.93" cy="93.25"/);
  const radii = [...map.svg.matchAll(/class="traffic-map__bubble"[^>]* r="([\d.]+)"/g)].map(match => Number(match[1]));
  assert.equal(radii.length, 3); assert(radii[0] > radii[1]);
  assert.match(map.label, /unique visitors/);
  assert.match(app.text(), /California, United States\s+12 edge views\s+8\s+12/);
  assert.equal(map.aspectRatio, 720 / 300);
  await app.system('dark');
  assert.notEqual(app.locationMap()?.svg, map.svg);
  await app.press('7d'); assert.equal(app.selected('7d'), true);
  assert.match(app.locationMap()?.svg ?? '', /Los Angeles/);
  await app.failLocationMap();
  assert.match(app.text(), /Location map image unavailable/);
  assert.match(app.text(), /England, United Kingdom\s+20 edge views\s+2\s+20/);
  assert(app.accessibleLabels().includes("United Kingdom. 2 unique visitors, 20 page views"));
  await app.system('light');
  assert.doesNotMatch(app.text(), /Location map image unavailable/);
});

await scenario('location world map has an explicit empty state', {
  initialSession: true, trafficProfile: 'detailed',
}, async app => {
  await app.press('Traffic'); assert.equal(app.locationMap(), null);
  assert.match(app.text(), /No location data yet/);
});

for (const platform of /** @type {const} */ (["ios", "android"])) await scenario(`statistics opens from the header and returns to the same site tab on ${platform}`, {
  initialSession: true, multipleSites: true, platform,
}, async app => {
  assert.equal(app.statisticsBesideAvatar(), true);
  await app.press("Traffic"); await app.press("7d");
  await app.press("Statistics");
  assert.equal(app.focused(), "header:All-sites traffic");
  assert.equal(app.homeIcon(), 2);
  assert.equal(app.buttonText("Dashboard"), "");
  assert.equal(app.statisticsBesideAvatar(), true);
  assert(!app.buttonLabels().some(label => /Back to .*dashboard/.test(label)));
  assert.match(app.text(), /All-sites traffic/);
  assert.doesNotMatch(app.text(), /\bStatistics\b|Reports across all sites you can access/);
  assert.match(app.text(), /Other site 23\s+visits ·\s+5\s+unique/);
  assert.match(app.text(), /Visitors 5 Recorded unique/);
  assert.doesNotMatch(app.text(), /Not collected|Total unavailable|Unique visitors are not collected/);
  assert.match(app.text(), /Aggregate site 12 visits · 0 unique/);
  assert.doesNotMatch(app.text(), /Selected-site report/);
  assert(app.requestURLs.some(url => new URL(url).searchParams.get("scope") === "visible"));
  assert(!app.requests.includes("/api/reports/traffic/portfolio/reports"));
  assert(!app.requests.includes("/api/reports/traffic/portfolio/schedule"));
  if (platform === "android") await app.back(); else await app.press("Dashboard");
  assert.equal(app.selected("Traffic"), true);
  assert.equal(app.selected("7d"), true);
  assert.equal(app.selected("Aggregate site"), true);
  await app.press("Reports");
  assert.match(app.text(), /Selected-site report/);
  assert.doesNotMatch(app.text(), /All-sites traffic/);
});


/** @type {import("../src/types").PortfolioTrafficSite[]} */
const recordedStatisticsSites = [
  { site_id: "aggregate-site", site_name: "Daily requests", visit_count: 12, unique_visitor_count: 0 },
  { site_id: "other-site", site_name: "Detailed traffic", visit_count: 23, unique_visitor_count: 5 },
  { site_id: "third-site", site_name: "More traffic", visit_count: 8, unique_visitor_count: 3 },
  { site_id: "empty-detailed", site_name: "Empty detailed", visit_count: 0, unique_visitor_count: 0 },
  { site_id: "empty-daily", site_name: "Empty daily", visit_count: 0, unique_visitor_count: 0 },
];
/** @typedef {Omit<import("../src/types").VisibleTrafficReport, "days">} StatisticsFixture */
/** @type {Array<[string, StatisticsFixture, number]>} */
const recordedStatisticsReports = [
  ["mixed", { scope: "visible", site_count: 5, visit_count: 43, unique_visitor_count: 8, sites: recordedStatisticsSites }, 8],
  ["detailed", { scope: "visible", site_count: 3, visit_count: 31, unique_visitor_count: 8, sites: recordedStatisticsSites.filter(site => ["other-site", "third-site", "empty-detailed"].includes(site.site_id)) }, 8],
  ["daily", { scope: "visible", site_count: 2, visit_count: 12, unique_visitor_count: 0, sites: recordedStatisticsSites.filter(site => ["aggregate-site", "empty-daily"].includes(site.site_id)) }, 0],
  ["zero traffic", { scope: "visible", site_count: 2, visit_count: 0, unique_visitor_count: 0, sites: recordedStatisticsSites.filter(site => site.visit_count === 0) }, 0],
  ["no sites", { scope: "visible", site_count: 0, visit_count: 0, unique_visitor_count: 0, sites: [] }, 0],
];
for (const platform of /** @type {const} */ (["ios", "android"])) await scenario(`statistics cards sort sites and reverse the active field on ${platform}`, {
  initialSession: true, platform, fontScale: platform === "ios" ? 3.5 : 1, portfolioReport: recordedStatisticsReports[0][1],
}, async app => {
  const names = () => app.buttonLabels().filter(label => label.startsWith("Open site ")).map(label => label.slice("Open site ".length));
  const reportRequests = () => app.requests.filter(path => path === "/api/reports/traffic/portfolio").length;
  const sortLabels = ["Sort by Visitors", "Sort by Visits", "Sort by Sites"];
  /** @param {string} label @param {string} direction @param {"↑" | "↓"} arrow @param {string[]} expectedNames */
  const expectSort = (label, direction, arrow, expectedNames) => {
    assert.deepEqual(sortLabels.filter(option => app.selected(option)), [label]);
    assert(app.buttonValue(label)?.endsWith(`, ${direction}`));
    assert.deepEqual(sortLabels.map(option => app.buttonText(option).match(/[↑↓]/)?.[0]),
      sortLabels.map(option => option === label ? arrow : undefined));
    assert.deepEqual(names(), expectedNames);
  };
  await app.press("Statistics");
  assert.deepEqual(app.buttonLabels().filter(label => label.startsWith("Sort by ")), sortLabels);
  expectSort("Sort by Visits", "Highest first", "↓", ["Detailed traffic", "Daily requests", "More traffic", "Empty daily", "Empty detailed"]);
  assert.equal(app.buttonValue("Sort by Visitors"), "8, Recorded unique");
  assert(!app.buttonLabels().includes("Sort"));

  await app.press("Sort by Visits");
  expectSort("Sort by Visits", "Lowest first", "↑", ["Empty daily", "Empty detailed", "More traffic", "Daily requests", "Detailed traffic"]);

  await app.press("Sort by Visitors");
  expectSort("Sort by Visitors", "Highest first", "↓", ["Detailed traffic", "More traffic", "Daily requests", "Empty daily", "Empty detailed"]);
  await app.press("Sort by Visitors");
  expectSort("Sort by Visitors", "Lowest first", "↑", ["Daily requests", "Empty daily", "Empty detailed", "More traffic", "Detailed traffic"]);
  assert.equal(reportRequests(), 1);

  await app.press("7 days");
  expectSort("Sort by Visitors", "Lowest first", "↑", ["Daily requests", "Empty daily", "Empty detailed", "More traffic", "Detailed traffic"]);
  assert.equal(reportRequests(), 2);

  await app.press("Sort by Sites");
  expectSort("Sort by Sites", "A–Z", "↑", ["Daily requests", "Detailed traffic", "Empty daily", "Empty detailed", "More traffic"]);
  await app.press("Sort by Sites");
  expectSort("Sort by Sites", "Z–A", "↓", ["More traffic", "Empty detailed", "Empty daily", "Detailed traffic", "Daily requests"]);

  await app.press("Dashboard"); await app.press("Statistics");
  expectSort("Sort by Sites", "Z–A", "↓", ["More traffic", "Empty detailed", "Empty daily", "Detailed traffic", "Daily requests"]);
});

for (const platform of /** @type {const} */ (["ios", "android"])) {
  for (const [profile, report, visitors] of recordedStatisticsReports) await scenario(`statistics shows recorded totals for ${profile} reports on ${platform}`, {
    initialSession: true, platform, portfolioReport: report,
  }, async app => {
    await app.press("Statistics");
    assert.match(app.text(), new RegExp(`Visitors ${visitors} Recorded unique Visits ↓ ${report.visit_count} Last 30 days Sites ${report.site_count}`));
    assert.doesNotMatch(app.text(), /Unavailable|Not collected|Total unavailable|Unique visitors are not collected/);
    for (const row of report.sites) {
      const label = `Open site ${row.site_name}`;
      const counts = `${row.visit_count} visits · ${row.unique_visitor_count} unique`;
      assert.equal(app.buttonText(label), `${row.site_name} ${counts}`);
      assert.equal(app.buttonValue(label), counts);
      assert.equal(app.statisticsSiteDirection(label), "row");
    }
    if (report.sites.length === 0) assert.match(app.text(), /No accessible sites/);
  });
}
await scenario("statistics gives site names and counts the full width at accessibility text sizes", {
  initialSession: true, fontScale: 3.5, portfolioReport: recordedStatisticsReports[0][1],
}, async app => {
  await app.press("Statistics");
  assert.equal(await app.layoutStatisticsTotals(313, 66), "column");
  assert.equal(app.statisticsSiteDirection("Open site Detailed traffic"), "column");
  assert.equal(app.buttonText("Open site Detailed traffic"), "Detailed traffic 23 visits · 5 unique");
});

/** @type {{initialSession: boolean, portfolioReport: StatisticsFixture}} */
const statisticsTotalFit = {
  initialSession: true,
  portfolioReport: { scope: "visible", site_count: 1, visit_count: 1624, unique_visitor_count: 0,
    sites: [{ ...recordedStatisticsSites[0], visit_count: 1624 }] },
};
await scenario("statistics stacks totals when a formatted count exceeds its card's width", statisticsTotalFit, async app => {
  await app.press("Statistics");
  assert.equal(await app.layoutStatisticsTotals(313, 66), "row");

  statisticsTotalFit.portfolioReport = {
    ...statisticsTotalFit.portfolioReport,
    visit_count: 100_000,
    sites: [{ ...recordedStatisticsSites[0], visit_count: 100_000 }],
  };
  await app.synchronizeStatistics();
  assert.equal(await app.layoutStatisticsTotals(313, 95), "column");
  assert.match(app.text(), /Visits ↓ 100,000 Last 30 days/);
  assert.equal(app.statisticsSiteDirection("Open site Daily requests"), "row");
  assert.equal(await app.layoutStatisticsTotals(370, 95), "row");
});
const updatingStatistics = { initialSession: true, portfolioReport: recordedStatisticsReports[0][1] };
await scenario("statistics updates the collected visitor total with the site rows", updatingStatistics, async app => {
  await app.press("Statistics");
  assert.match(app.text(), /Visitors 8 Recorded unique/);
  updatingStatistics.portfolioReport = {
    ...updatingStatistics.portfolioReport,
    visit_count: 45,
    unique_visitor_count: 9,
    sites: recordedStatisticsSites.map(site => site.site_id === "empty-detailed" ? { ...site, visit_count: 2, unique_visitor_count: 1 } : site),
  };
  await app.synchronizeStatistics();
  assert.match(app.text(), /Visitors 9 Recorded unique Visits ↓ 45 Last 30 days/);
  assert(app.buttonText("Open site Empty detailed").includes("2 visits · 1 unique"));
});

for (const platform of /** @type {const} */ (["ios", "android"])) await scenario(`statistics account settings keeps dashboard selection on ${platform}`, {
  initialSession: true, multipleSites: true, platform,
}, async app => {
  await app.press("Other site"); await app.press("Traffic"); await app.press("7d");
  await app.press("Statistics");
  assert(app.buttonLabels().includes("Dashboard"));
  assert.equal(app.statisticsBesideAvatar(), true);
  await app.press("Account menu"); await app.press("Settings");
  assert(!app.buttonLabels().some(label => /Back to .*dashboard/.test(label)));
  await app.press("Close settings");
  assert.equal(app.selected("Other site"), true);
  assert.equal(app.selected("Traffic"), true);
  assert.equal(app.selected("7d"), true);
  assert(!app.buttonLabels().includes("Close account menu"));
});

await scenario("statistics report rows open the chosen team site overview and preserve the interval", {
  initialSession: true, multipleSites: true,
}, async app => {
  await app.press("Traffic"); await app.press("7d");
  await app.press("Statistics");
  await app.press("Open site Other site");
  assert.equal(app.selected("Other site"), true);
  assert.equal(app.selected("Overview"), true);
  assert.match(app.text(), /Requests 23/);
  await app.press("Traffic"); assert.equal(app.selected("7d"), true);
});

for (const options of [{ emptySites: true }, { dashboardFailure: true }, { sitesFailure: true }]) await scenario("statistics remains available without a site dashboard " + JSON.stringify(options), {
  initialSession: true, ...options,
}, async app => {
  await app.press("Statistics");
  assert.match(app.text(), /All-sites traffic/);
  assert.match(app.text(), options.emptySites ? /No accessible sites/ : /Visits ↓ 35/);
});

await scenario("statistics automatically updates on foreground and re-entry", { initialSession: true }, async app => {
  assert(!app.requests.includes("/api/reports/traffic/portfolio"));
  await app.press("Statistics"); assert.match(app.text(), /Visits ↓ 35/);
  await app.system("light", true); assert.match(app.text(), /Visits ↓ 58/);
  await app.press("Dashboard"); await app.press("Statistics");
  assert.equal(app.requests.filter(path => path === "/api/reports/traffic/portfolio").length, 3);
});

const windowedStatistics = { initialSession: true, deferPortfolio: true, portfolioReport: recordedStatisticsReports[0][1] };
await scenario("statistics date range updates totals and rows and ignores an older response", windowedStatistics, async app => {
  await app.press("Traffic"); await app.press("All");
  await app.press("Statistics");
  assert.equal(app.selected("30 days"), true);

  const detailedSite = { ...recordedStatisticsSites[1], visit_count: 7, unique_visitor_count: 3 };
  windowedStatistics.portfolioReport = {
    scope: "visible", site_count: 1, visit_count: 7, unique_visitor_count: 3, sites: [detailedSite],
  };
  await app.press("7 days");
  assert.equal(app.selected("7 days"), true);
  assert.match(app.text(), /Visitors 3 Recorded unique Visits ↓ 7 Last 7 days/);
  assert.equal(app.buttonValue("Open site Detailed traffic"), "7 visits · 3 unique");
  await app.release();
  assert.match(app.text(), /Visits ↓ 7 Last 7 days/);
  assert.doesNotMatch(app.text(), /Visits ↓ 43/);

  windowedStatistics.portfolioReport = {
    ...windowedStatistics.portfolioReport, visit_count: 2, unique_visitor_count: 1,
    sites: [{ ...detailedSite, visit_count: 2, unique_visitor_count: 1 }],
  };
  await app.press("1 day");
  assert.equal(app.selected("1 day"), true);
  assert.match(app.text(), /Visitors 1 Recorded unique Visits ↓ 2 Last 1 day/);
  assert.equal(app.buttonValue("Open site Detailed traffic"), "2 visits · 1 unique");
  await app.system("light", true);
  await app.press("Dashboard");
  assert.equal(app.selected("All"), true);
  await app.press("Statistics");
  assert.equal(app.selected("1 day"), true);
  const queries = app.requestURLs.map(url => new URL(url))
    .filter(url => url.pathname === "/api/reports/traffic/portfolio");
  assert.deepEqual(queries.map(url => url.searchParams.get("days")), ["30", "7", "1", "1", "1"]);
  assert(queries.every(url => url.searchParams.get("scope") === "visible"));
});

const recoverableStatistics = { initialSession: true, portfolioFailure: true };
await scenario("statistics recovers from a request failure on foreground", recoverableStatistics, async app => {
  await app.press("Statistics"); assert.match(app.text(), /All-sites report data unavailable/);
  recoverableStatistics.portfolioFailure = false;
  await app.system("light", true);
  assert.match(app.text(), /Visits ↓ 58/); assert.doesNotMatch(app.text(), /Request failed|data unavailable/);
});

const reconnectedStatistics = { initialSession: true, portfolioFailure: true };
await scenario("statistics recovers after reconnection while the screen remains open", reconnectedStatistics, async app => {
  await app.press("Statistics"); assert.match(app.text(), /Request failed with 500/);
  reconnectedStatistics.portfolioFailure = false;
  await app.synchronizeStatistics();
  assert.match(app.text(), /Visits ↓ 58/); assert.doesNotMatch(app.text(), /Request failed|data unavailable/);
  const count = app.requests.filter(path => path === "/api/reports/traffic/portfolio").length;
  await app.press("Dashboard"); await app.synchronizeStatistics();
  assert.equal(app.requests.filter(path => path === "/api/reports/traffic/portfolio").length, count);
});

let reportSiteAccess = true;
await scenario("statistics rejects a site row after access is removed", {
  initialSession: true, siteList: () => reportSiteAccess ? [site, { ...site, id:"other-site", name:"Other site", access_role:"team_member" }] : [site],
}, async app => {
  await app.press("Statistics"); reportSiteAccess = false;
  await app.press("Open site Other site");
  assert.match(app.text(), /Site access is no longer available/);
  assert.match(app.text(), /All-sites traffic/);
  await app.press("Dashboard"); assert.equal(app.selected("Aggregate site"), true);
});

await scenario("mobile avatar resolves the authenticated API image address", {
  initialSession: true, account: { ...account, avatar: { url: "/api/me/avatar?v=123" } },
}, async app => {
  assert(app.requests.includes("/api/me/avatar"), "the photo uses the authenticated fetch transport");
  await app.waitFor(() => app.imageUris().some(value => value.startsWith("data:image/png;base64,")));
});

await scenario("mobile avatar shows the email initial until the photo loads and after a load failure", {
  initialSession: true, account: { ...account, avatar: { url: "/api/me/avatar?v=123" } },
}, async app => {
  assert.equal(app.buttonText("Account menu"), "O");
  await app.avatarEvent("load");
  assert.equal(app.buttonText("Account menu"), "");
  await app.avatarEvent("error");
  assert.equal(app.buttonText("Account menu"), "O");
});

await scenario("mobile avatar keeps the email initial when the backend inline SVG cannot be decoded", {
  initialSession: true, account: { ...account, avatar: { url: "data:image/svg+xml;base64,PHN2Zy8+" } },
}, async app => {
  assert.equal(app.buttonText("Account menu"), "O");
  await app.avatarEvent("error");
  assert.equal(app.buttonText("Account menu"), "O");
});

await scenario("mobile avatar resets on an account change and ignores the previous image completion", {
  initialSession: true, account: { ...account, avatar: { url: "/api/me/avatar?v=123" } },
}, async app => {
  await app.waitFor(() => app.imageUris().length > 0);
  const oldImageLoad = app.avatarCallback("load");
  await app.avatarEvent("load");
  app.setAccount({ email: "zoe@example.com", name: "Zoe", role: "user", avatar: { url: "/api/me/avatar?v=123" } });
  await app.refresh();
  assert.equal(app.buttonText("Account menu"), "Z");
  await act(async () => oldImageLoad());
  assert.equal(app.buttonText("Account menu"), "Z");
  await app.avatarEvent("load");
  assert.equal(app.buttonText("Account menu"), "");
  await app.press("Account menu"); await app.press("Settings"); await app.press("Sign out");
  assert.equal(app.imageUris().length, 0);
});

await scenario("mobile account photo recovers an expired API session once", {
  initialSession: true, avatarMode: "refresh", account: { ...account, avatar: { url: "/api/me/avatar?v=123" } },
}, async app => {
  await app.waitFor(() => app.imageUris().some(uri => uri.startsWith("data:image/png;base64,")));
  assert.equal(app.requests.filter(path => path === "/auth/refresh").length, 1);
  assert.equal(app.requests.filter(path => path === "/api/me/avatar").length, 2);
  await app.waitFor(() => app.imageUris().some(value => value.startsWith("data:image/png;base64,")));
});
await scenario("mobile account photo accepts the API generic binary response", {
  initialSession: true, avatarMode: "octet-stream", account: { ...account, avatar: { url: "/api/me/avatar?v=123" } },
}, async app => {
  await app.waitFor(() => app.imageUris().some(value => value.startsWith("data:application/octet-stream;base64,")));
  await app.avatarEvent("load");
  assert.equal(app.buttonText("Account menu"), "");
});
for (const avatarMode of /** @type {const} */ (["expired", "failed", "invalid", "oversized", "conversion", "conversion-throw"])) {
  await scenario(`mobile account photo keeps the initial and account menu after ${avatarMode}`, {
    initialSession: true, avatarMode, account: { ...account, avatar: { url: "/api/me/avatar?v=123" } },
  }, async app => {
    app.expectSignedIn();
    assert.equal(app.buttonText("Account menu"), "O");
    assert.equal(app.imageUris().length, 0);
    await app.press("Account menu"); await app.press("Settings");
    assert.match(app.text(), /owner@example.com/);
  });
}

await scenario("mobile photo recovers on foreground and resets same-image decoding across overlapping requests", {
  initialSession: true, avatarMode: "failed", account: { ...account, avatar: { url: "/api/me/avatar?v=123" } },
}, async app => {
  assert.equal(app.imageUris().length, 0);
  app.recoverPhoto();
  await app.system("light", true);
  await app.waitFor(() => app.imageUris().some(uri => uri.startsWith("data:image/png;base64,")));
  await app.avatarEvent("load"); assert.equal(app.buttonText("Account menu"), "");
  const previousError = app.avatarCallback("error");
  app.holdNextPhoto();
  await app.system("light", true);
  assert.equal(app.buttonText("Account menu"), "O");
  await app.system("light", true);
  assert.equal(app.buttonText("Account menu"), "O");
  await app.avatarEvent("load");
  const currentImage = app.imageUris()[0];
  await act(async () => previousError());
  await app.releasePhoto();
  assert.equal(app.imageUris()[0], currentImage);
  assert.equal(app.buttonText("Account menu"), "");
  assert.equal(app.requests.filter(path => path === "/auth/refresh").length, 0);
});

for (const [action, tab, heading, detail] of [
  ["View feedback", "Feedback", "Feedback", "No feedback yet."],
  ["View subscribers", "Subscribers", "Subscribers", "No subscribers yet."],
  ["View traffic", "Traffic", "Traffic", "Daily counts"],
  ["View health", "Health", "Health", "Health monitor is not available."],
  ["View Sentry", "LA Sentry", "LA Sentry", "No LA Sentry issues."],
]) await scenario(`overview card ${action} opens the corresponding tab`, { initialSession: true, multipleSites: true }, async app => {
  await app.press("Other site"); await app.press("Traffic"); await app.press("7d"); await app.press("Overview");
  const requestCount = app.requests.length;
  const dismissals = app.keyboardDismissals();
  await app.press(action);
  assert(app.selected(tab));
  assert.match(app.text(), new RegExp(detail.replaceAll(".", "\\.")));
  assert.equal(app.focused(), `header:${heading}`);
  assert.equal(app.keyboardDismissals(), dismissals + 1);
  assert.equal(app.lastInterval(), "7days");
  assert(app.selected("Other site"));
  assert.equal(app.requests.length, requestCount);
  assert(!app.buttonLabels().some(label => label.startsWith("View ")));
});

for (const platform of /** @type {const} */ (["ios", "android"])) await scenario(`${platform} selects a site in the strip without a duplicate card`, {
  initialSession: true, multipleSites: true, platform,
}, async app => {
  assert.equal(app.text().match(/Aggregate site/g)?.length, 1);
  assert(app.selected("Aggregate site"));
  assert.match(app.buttonText("Aggregate site"), /https:\/\/example\.com.*Admin/);

  await app.press("Other site");
  assert(app.selected("Other site"));
  assert(!app.selected("Aggregate site"));
  assert.equal(app.text().match(/Other site/g)?.length, 1);
  assert.match(app.buttonText("Other site"), /https:\/\/other\.example.*Team member/);
  assert.match(app.text(), /Requests 23/);
});

await scenario("site strip chevrons track scroll edges, resizing, and filtering", { initialSession: true, multipleSites: true }, async app => {
  const cards = [
    { label: "Aggregate site", x: 0, width: 184 },
    { label: "Other site", x: 194, width: 184 },
  ];
  await app.layoutSiteStrip(320, 378, cards);
  assert.deepEqual(app.siteStripChevrons(), ["right"]);
  await app.scrollSiteStrip(28, 320, 378);
  assert.deepEqual(app.siteStripChevrons(), ["left", "right"]);
  await app.scrollSiteStrip(58, 320, 378);
  assert.deepEqual(app.siteStripChevrons(), ["left"]);
  await app.scrollSiteStrip(66, 320, 378);
  assert.deepEqual(app.siteStripChevrons(), ["left"], "overscroll does not reveal a right chevron");
  await app.scrollSiteStrip(-8, 320, 378);
  assert.deepEqual(app.siteStripChevrons(), ["right"], "overscroll does not reveal a left chevron");

  await app.layoutSiteStrip(400, 378);
  assert.deepEqual(app.siteStripChevrons(), []);
  await app.layoutSiteStrip(320, 378);
  assert.deepEqual(app.siteStripChevrons(), ["right"]);
  await app.scrollSiteStrip(58, 320, 378);
  await app.press("Other site");
  assert.deepEqual(app.siteStripChevrons(), ["left"], "selecting the visible card keeps the scroll position");

  await app.press("Find sites");
  await app.type("Filter sites", "other");
  await app.layoutSiteStrip(320, 184, [{ label: "Other site", x: 0, width: 184 }]);
  assert.deepEqual(app.siteStripChevrons(), []);
  await app.type("Filter sites", "nothing-matches");
  assert.deepEqual(app.siteStripChevrons(), []);
  assert.match(app.text(), /Requests 23/);

  await app.press("Clear site filter");
  await app.layoutSiteStrip(320, 378, cards);
  assert.deepEqual(app.siteStripChevrons(), ["left"], "the selected card is revealed when it returns to the strip");
  const scrollCount = app.siteStripScrollRequests().length;
  await app.remount();
  await app.layoutSiteStrip(320, 378, cards);
  assert(app.selected("Other site"));
  assert.deepEqual(app.siteStripScrollRequests().slice(scrollCount), [{ x: 58, animated: false }]);
  assert.deepEqual(app.siteStripChevrons(), ["left"], "the restored selection is visible");
});

await scenario("site cards grow with text size and fit the strip viewport", { initialSession: true, multipleSites: true, fontScale: 2 }, async app => {
  await app.layoutSiteStrip(320, 650, [
    { label: "Aggregate site", x: 0, width: 320 },
    { label: "Other site", x: 330, width: 320 },
  ]);
  assert.equal(app.siteCardWidth("Aggregate site"), 320);
  assert.deepEqual(app.siteStripChevrons(), ["right"]);
  await app.press("Other site");
  assert(app.selected("Other site"));
  assert.deepEqual(app.siteStripChevrons(), ["left"]);
});

for (const platform of ["ios", "android"]) await scenario(`${platform} site filter matches names and origins while preserving selection`, {
  initialSession:true, multipleSites:true, platform:/** @type {"ios"|"android"} */(platform),
}, async app => {
  assert.equal(app.buttonText("Find sites").trim(), "");
  assert(!app.expanded("Find sites")); assert.equal(app.inputValue("Filter sites"), null);
  assert.doesNotMatch(app.text(), /Find sites|Filter sites/);
  await app.press("Find sites"); assert(app.expanded("Find sites"));
  assert.equal(app.inputValue("Filter sites"), "");
  assert(app.siteFilterInline(), "the input shares the horizontal Sites heading row");
  const requestCount=app.requests.length;
  await app.type("Filter sites", "  aGgReGaTe  ");
  assert(app.buttonLabels().includes("Aggregate site")); assert(!app.buttonLabels().includes("Other site"));
  await app.type("Filter sites", "OTHER.EXAMPLE");
  assert(!app.buttonLabels().includes("Aggregate site")); assert(app.buttonLabels().includes("Other site"));
  assert.match(app.text(), /Viewing Aggregate site/);
  assert.match(app.text(), /Requests 12/);
  await app.type("Filter sites", "nothing-matches");
  assert.match(app.text(), /No sites match/); assert.match(app.text(), /Requests 12/);
  assert.match(app.text(), /Viewing Aggregate site/);
  assert(app.expanded("Find sites")); assert.equal(app.requests.length,requestCount);
  await app.press("Clear site filter");
  assert.equal(app.inputValue("Filter sites"), ""); assert.equal(app.focused(), "search:Filter sites");
  assert(app.buttonLabels().includes("Aggregate site")); assert(app.buttonLabels().includes("Other site"));
  assert.doesNotMatch(app.text(), /Viewing Aggregate site/);
  await app.type("Filter sites", "other");
  const dismissed=app.keyboardDismissals();
  await app.press("Other site");
  assert.match(app.text(), /Requests 23/); assert.equal(app.inputValue("Filter sites"), "other");
  assert.doesNotMatch(app.text(), /Viewing Other site/);
  assert.equal(app.keyboardDismissals(),dismissed+1);
  await app.press("Find sites");
  assert.equal(app.inputValue("Filter sites"), null); assert(!app.expanded("Find sites"));
  assert.equal(app.keyboardDismissals(),dismissed+2);
  assert(app.buttonLabels().includes("Aggregate site")); assert(app.buttonLabels().includes("Other site"));
  await app.press("Find sites"); assert.equal(app.inputValue("Filter sites"), "");
});

await scenario("RTL site strip uses physical edges and restores a card at the left edge", {
  initialSession: true, multipleSites: true, platform: "android", direction: "rtl",
}, async app => {
  const cards = [
    { label: "Aggregate site", x: 194, width: 184 },
    { label: "Other site", x: 0, width: 184 },
  ];
  await app.layoutSiteStrip(320, 378);
  await app.scrollSiteStrip(58, 320, 378);
  assert.deepEqual(app.siteStripGutters(), ["left", null]);
  await app.scrollSiteStrip(22, 320, 378);
  assert.deepEqual(app.siteStripGutters(), ["left", "right"]);
  await app.scrollSiteStrip(0, 320, 378);
  assert.deepEqual(app.siteStripGutters(), [null, "right"]);

  await app.layoutSiteStrip(320, 378, cards);
  await app.press("Other site");
  const scrollCount = app.siteStripScrollRequests().length;
  await app.remount();
  await app.layoutSiteStrip(320, 378, cards);
  assert(app.selected("Other site"));
  assert.deepEqual(app.siteStripScrollRequests().slice(scrollCount), [{ x: 0, animated: false }]);
  assert.deepEqual(app.siteStripGutters(), [null, "right"]);
});

for (const separator of [" ", ",", ";"]) await scenario(`site filter matches a secondary configured origin separated by ${JSON.stringify(separator)}`, {
  initialSession:true, siteList:() => [{...site,allowed_origin:`https://primary.example${separator}https://Second.Example:8443`}],
}, async app => {
  await app.press("Find sites"); await app.type("Filter sites", "SECOND.EXAMPLE");
  assert(app.buttonLabels().includes("Aggregate site")); assert.doesNotMatch(app.text(), /No sites match/);
  await app.type("Filter sites", " "); assert(app.buttonLabels().includes("Aggregate site"));
});
let currentFilterSites=[site,{...site,id:"other-site",name:"Other site",allowed_origin:"https://other.example"}];
await scenario("site filter derives matches from updated sites without changing the selected dashboard", {
  initialSession:true,siteList:()=>currentFilterSites,
}, async app => {
  await app.press("Find sites"); await app.type("Filter sites", "brand"); assert.match(app.text(),/No sites match/);
  currentFilterSites=[site,{...site,id:"other-site",name:"Brand studio",allowed_origin:"https://other.example"}];
  await app.refresh();
  assert.equal(app.inputValue("Filter sites"),"brand"); assert(app.buttonLabels().includes("Brand studio"));
  assert.match(app.text(),/Requests 12/);
});
await scenario("site filter clears when the authenticated dashboard is replaced", {initialSession:true,multipleSites:true}, async app => {
  await app.press("Find sites"); await app.type("Filter sites","other");
  await app.press("Account menu"); await app.press("Settings"); await app.press("Sign out"); await app.signIn();
  await app.waitFor(() => app.buttonLabels().includes("Aggregate site"));
  assert.equal(app.inputValue("Filter sites"),null); assert(!app.expanded("Find sites"));
  assert(app.buttonLabels().includes("Other site"));
});

const intervalChoices = [["All", "all", 40], ["30d", "30days", 30], ["7d", "7days", 7], ["1d", "1day", 1]];
for (const trafficProfile of ["detailed", "aggregate"]) await scenario(`${trafficProfile} traffic applies every interval to all permitted panels`, {
  initialSession: true, trafficProfile: /** @type {"detailed"|"aggregate"} */ (trafficProfile), multipleSites: true,
  intervalCounts: {all:40,"30days":30,"7days":7,"1day":1},
  trend: (_siteID, interval) => [{date:"2026-10-27",page_views:interval === "7days" ? 7 : 1,unique_visitors:trafficProfile === "aggregate" ? null : 1}],
}, async app => {
  await app.press("Traffic");
  assert.deepEqual(app.buttonLabels().filter(label => intervalChoices.some(([choice]) => choice === label)), ["All","30d","7d","1d"]);
  /** @param {string} siteID @param {string} interval @param {number} count @param {number} requestStart */
  const expectWindow = (siteID, interval, count, requestStart) => {
    const urls=app.requestURLs.slice(requestStart).map(value => new URL(value));
    const traffic=urls.filter(url => /\/visits\//.test(url.pathname));
    const endpoints=trafficProfile === "aggregate" ? ["stats","trend"] : ["stats","trend","attribution","engagement","devices","locations"];
    assert.deepEqual(traffic.map(url => url.pathname.split("/").at(-1)).sort(), endpoints.sort());
    for (const url of traffic) {
      assert.equal(url.pathname.split("/")[3],siteID);
      assert.equal(url.searchParams.get("interval"), interval);
      assert.equal(url.searchParams.get("sort"), trafficProfile === "detailed" && ["stats", "attribution", "devices", "locations"].some(suffix => url.pathname.endsWith(`/visits/${suffix}`)) ? "unique_visitors" : null);
    }
    assert.match(app.text(),new RegExp(`${trafficProfile === "aggregate" ? "Accepted requests" : "Page views"} ${count}\\b`));
    if (trafficProfile === "detailed") {
      assert(app.locationMap()?.svg.includes(`Place ${interval}`));
      assert(app.text().includes(`/page-${interval}`)); assert(app.text().includes(`source-${interval}`)); assert(app.text().includes("California, United States"));
      assert.match(app.text(),new RegExp(`Unique visitors ${count}\\b`));
    } else assert.match(app.text(),/Unique visitors.*unavailable/);
  };
  for (const [label, interval, count] of intervalChoices) {
    const requestStart=app.requestURLs.length;
    await app.press(String(label));
    assert(app.selected(String(label)), `${label} is selected`);
    for (const [other] of intervalChoices) if (other !== label) assert(!app.selected(String(other)));
    expectWindow("aggregate-site",String(interval),Number(count),requestStart);
  }
  await app.press("7d");
  const requestStart=app.requestURLs.length;
  await app.press("Other site");
  assert(app.selected("7d")); expectWindow("other-site","7days",107,requestStart);
  assert.equal(app.requests.some(path => /\/(attribution|engagement|devices|locations)$/.test(path)),trafficProfile === "detailed");
});

await scenario("avatar opens account settings", { initialSession: true }, async (app) => {
  assert.doesNotMatch(app.text(), /Sign out/);
  await app.press("Account menu");
  await app.press("Settings");
  assert.match(app.text(), /owner@example.com/);
  assert.match(app.text(), /Account role/);
  assert.match(app.text(), /Sign out/);
});

await scenario("settings preserve selection and show distinct account and site roles", { initialSession: true, multipleSites: true }, async (app) => {
  await app.press("Other site"); await app.press("Traffic"); await app.press("1d");
  await app.press("Account menu"); await app.press("Close account menu");
  assert.doesNotMatch(app.text(), /Settings/);
  await app.press("Account menu"); await app.press("Settings");
  assert.match(app.text(), /Email owner@example.com Account role Admin/);
  assert.match(app.text(), /Aggregate site Site role:\s+Admin/);
  assert.match(app.text(), /Other site Site role:\s+Team member/);
  await app.press("Close settings");
  assert.match(app.text(), /Other site/); assert.match(app.text(), /Daily counts/);
  assert.match(app.text(), /Accepted requests 23/); assert.equal(app.lastInterval(),"1day");
  assert.doesNotMatch(app.text(), /Sign out/);
});
for (const platform of ["ios", "android"]) await scenario(`${platform} menu dismissal restores focus and settings receives focus`, {initialSession:true,platform:/** @type {"ios"|"android"} */(platform)}, async app => {
  await app.press("Account menu"); assert.equal(app.focused(),"button:Settings");
  await app.press("Close account menu"); assert.equal(app.focused(),"button:Account menu");
  await app.press("Account menu"); await app.back(); assert.equal(app.focused(),"button:Account menu");
  await app.press("Account menu"); await app.press("Settings"); assert.equal(app.focused(),"header:Settings");
});
await scenario("settings show an account image and non-admin role", {
  initialSession: true, account:{email:"team@example.com",name:"Teammate",role:"user",avatar:{url:"https://example.com/avatar.png"}},
}, async app => {
  await app.waitFor(() => app.imageUris().some(value => value.startsWith("data:image/png;base64,")));
  await app.press("Account menu"); await app.press("Settings");
  assert.match(app.text(), /team@example.com Account role User/);
});
await scenario("menu and settings support back navigation and email initials", {initialSession:true,account:{email:"zoe@example.com",name:"Operator",role:"user"}}, async app => {
  assert.equal(app.buttonText("Account menu"),"Z");
  await app.press("Account menu"); await app.back(); assert.doesNotMatch(app.text(), /Settings/);
  await app.press("Account menu"); await app.press("Settings"); await app.back(); app.expectSignedIn();
});
for (const empty of [false,true]) await scenario(`settings show ${empty ? "empty" : "failed"} site role state`, {initialSession:true,emptySites:empty,sitesFailure:!empty}, async app => {
  await app.press("Account menu"); await app.press("Settings"); assert.match(app.text(),/owner@example.com Account role Admin/);
  assert.match(app.text(),empty ? /No site access/ : /Site roles could not be loaded/);
});
await scenario("failed sign-out stays in settings with an actionable error", {initialSession:true,logoutFailure:true}, async app => {
  await app.press("Account menu"); await app.press("Settings"); await app.press("Sign out");
  assert.match(app.text(), /Could not sign out.*500/); assert.match(app.text(), /Account role/);
  await app.press("Close settings"); app.expectSignedIn();
});
await scenario("themes follow system changes, persist, and apply throughout the app", {initialSession:true,systemTheme:"dark"}, async app => {
  assert.equal(app.background(),"#101816"); assert.equal(app.statusBarStyle(),"light");
  await app.press("Account menu"); await app.press("Settings"); assert(app.selected("System"));
  await app.press("Light"); assert.equal(app.nativeAppearance(),"light"); assert.equal(app.background(),"#f5f7f6"); assert.equal(app.storedTheme(),"light");
  await app.system("light"); await app.system("dark"); assert.equal(app.background(),"#f5f7f6"); assert(app.selected("Light"));
  await app.press("Dark"); await app.system("light"); assert.equal(app.background(),"#101816"); assert(app.selected("Dark"));
  await app.press("Close settings"); assert.equal(app.background(),"#101816");
  await app.remount(); assert.equal(app.background(),"#101816");
  await app.press("Account menu"); await app.press("Settings"); assert(app.selected("Dark"));
  await app.press("System"); assert.equal(app.nativeAppearance(),"unspecified"); assert.equal(app.background(),"#f5f7f6");
  await app.system("dark"); assert.equal(app.background(),"#101816");
  await app.system("light",true); assert.equal(app.background(),"#f5f7f6");
  assert.equal(app.storedTheme(),"system");
  await app.press("Dark"); await app.press("Sign out"); assert.equal(app.background(),"#101816");
  assert.match(app.text(), /Sign in with Google/);
});
await scenario("theme writes are serialized and retain the latest selected choice", {initialSession:true,holdWrites:true,failFirstWrite:true}, async app => {
  await app.press("Account menu"); await app.press("Settings");
  await app.press("Dark"); await app.press("Light"); assert(app.selected("Light")); assert.match(app.text(),/Saving theme/);
  await app.releaseWrite(); assert(app.selected("Light")); assert.match(app.text(),/Saving theme/); assert.doesNotMatch(app.text(),/Could not save/);
  await app.releaseWrite(); assert.equal(app.storedTheme(),"light"); assert(app.selected("Light"));
});
await scenario("theme write errors remain visible and the selected choice can recover", {initialSession:true,storageFailure:true}, async app => {
  await app.press("Account menu"); await app.press("Settings"); await app.press("Dark");
  assert.equal(app.background(),"#101816"); assert.match(app.text(),/Could not save theme preference/);
  assert.equal(app.storedTheme(),undefined); app.recoverStorage(); await app.press("Dark");
  assert.equal(app.storedTheme(),"dark"); assert.doesNotMatch(app.text(),/Could not save/);
});
for (const corrupt of [false,true]) await scenario(`theme read ${corrupt ? "invalid value" : "failure"} is visible and recoverable`, {
  initialSession:true, readFailure:!corrupt, storedTheme:corrupt ? "obsolete-theme" : undefined,
}, async app => {
  await app.press("Account menu"); await app.press("Settings"); assert.match(app.text(),/Could not load theme preference/);
  assert(!app.selected("System")); app.recoverStorage();
  if (!corrupt) { await app.system("dark",true); assert(app.selected("System")); }
  await app.press("Light"); assert.equal(app.storedTheme(),"light");
});

for (const recentVisits of [[], [{
  url: "https://example.com/individual-visit", path: "/individual-visit", ip: "192.0.2.1", country: "Test country",
  browser: "Test browser", user_agent: "Test agent", referrer: "https://referrer.example/", visitor_id: "individual-visitor",
  occurred_at: 1793131200,
}]]) {
  await scenario(`mobile Traffic omits ${recentVisits.length ? "populated" : "empty"} recent visits`, {
    initialSession: true, trafficProfile: "detailed", trend: () => trendPoints, recentVisits,
  }, async (app) => {
    await app.press("Traffic");
    const expectTraffic = () => {
      assert.doesNotMatch(app.text(), /Recent visits|No recent visits|individual-visit|individual-visitor|referrer\.example|Test browser/);
      for (const section of ["Page views", "Unique visitors", "Returning", "Pages/visitor", "Trend", "Top pages", "Attribution", "Devices", "Locations"]) {
        assert.ok(app.text().includes(section), `${section} remains visible`);
      }
      assert.equal(app.trend()[0][0], "2026-10-19");
    };
    expectTraffic();
    await app.press("1d");
    expectTraffic();
    await app.press("Other site");
    expectTraffic();
  });
}

await scenario("mobile traffic uses unique counts for values, bars, and ranked breakdowns", {
  initialSession: true, trafficProfile: "detailed", uniqueTraffic: true, trend: () => trendPoints,
}, async app => {
  assert.equal(app.buttonText("View traffic"), "Unique visitors 8 12 page views");
  await app.press("Traffic");
  assert.match(app.text(), /Unique visitors 8/);
  assert.match(app.text(), /Page views 12/);
  assert.match(app.text(), /Returning 25% 2 returning visitors/);
  for (const suffix of ["stats", "attribution", "devices", "locations"]) {
    assert(app.requestURLs.some(address => { const url = new URL(address); return url.pathname.endsWith(`/visits/${suffix}`) && url.searchParams.get("sort") === "unique_visitors"; }));
  }
  assert.deepEqual(app.trend(), trendPoints.map(point => [point.date, String(point.page_views), String(point.unique_visitors)]));
  for (const [reach, busy] of [["/reach", "/busy"], ["reach-source", "busy-source"], ["Mobile", "Desktop"]]) {
    assert.deepEqual(app.bar(reach), { value: "3 unique visitors, 3 page views", width: "100%" });
    assert.deepEqual(app.bar(busy), { value: "1 unique visitors, 20 page views", width: "33%" });
    assert(app.text().indexOf(reach) < app.text().indexOf(busy));
  }
  await app.press("7d");
  assert(app.requestURLs.some(address => address.includes("interval=7days") && address.includes("sort=unique_visitors")));
});

await scenario("detailed Trend follows Locations and plots dates chronologically with labeled axes", {
  initialSession: true, trafficProfile: "detailed", trend: () => trendPoints,
}, async (app) => {
  await app.press("Traffic");
  assert.deepEqual(app.trend(), [
    ["2026-10-19", "13", "3"], ["2026-10-20", "0", "0"],
    ["2026-10-21", "7", "5"], ["2026-10-22", "0", "0"],
  ], app.text());
  assert(app.text().indexOf("Locations") < app.text().indexOf("Trend"));
  assert.match(app.text(), /Date \(UTC\)/);
  assert.equal(app.graph().yLabel, "Unique visitors");
  assert.equal(app.graph().segments.length, 3);
  assert.equal(app.bar("2026-10-21"), null);
});
await scenario("detailed Trend plots the complete selected interval", {
  initialSession: true, trafficProfile: "detailed",
  trend: () => Array.from({ length: 11 }, (_, index) => ({
    date: `2026-10-${String(index + 10).padStart(2, "0")}`, page_views: 30 - index, unique_visitors: index === 0 ? 999 : index,
  })),
}, async (app) => {
  await app.press("Traffic");
  const rows = app.trend();
  assert.equal(rows.length, 11);
  assert.equal(rows[0][0], "2026-10-10");
  assert.equal(rows.at(-1)?.[0], "2026-10-20");
});
let otherSiteTrend = [{ date: "2026-10-23", page_views: 12, unique_visitors: 2 }, { date: "2026-10-24", page_views: 8, unique_visitors: 6 }];
await scenario("Trend order follows interval changes, site changes, and refreshed data", {
  initialSession: true, trafficProfile: "detailed",
  trend: (siteID, interval) => siteID === "other-site"
    ? otherSiteTrend
    : interval === "1day" ? [{ date: "2026-10-27", page_views: 9, unique_visitors: 4 }] : trendPoints,
}, async (app) => {
  await app.press("Traffic");
  await app.press("1d");
  assert.deepEqual(app.trend(), [["2026-10-27", "9", "4"]]);
  await app.press("All");
  assert.equal(app.trend()[0][0], "2026-10-19");
  await app.press("Other site");
  assert.deepEqual(app.trend().map(([date]) => date), ["2026-10-23", "2026-10-24"]);
  otherSiteTrend = [{ date: "2026-10-23", page_views: 15, unique_visitors: 9 }, { date: "2026-10-24", page_views: 8, unique_visitors: 6 }];
  await app.refresh();
  assert.deepEqual(app.trend(), [["2026-10-23", "15", "9"], ["2026-10-24", "8", "6"]]);
});
await scenario("empty detailed Trend keeps its empty state", {
  initialSession: true, trafficProfile: "detailed", trend: () => [],
}, async (app) => {
  await app.press("Traffic");
  assert.match(app.text(), /No trend data yet/);
  assert.deepEqual(app.trend(), []);
});
await scenario("aggregate Daily counts preserve date order and unavailable unique counts", {
  initialSession: true, trend: () => trendPoints.map(point => ({ ...point, unique_visitors: null })),
}, async (app) => {
  await app.press("Traffic");
  assert.match(app.text(), /Daily counts/);
  assert.deepEqual(app.trend(), trendPoints.map(point => [point.date, String(point.page_views), "Unavailable"]));
  assert.equal(app.graph().yLabel, "Requests");
  assert.match(app.text(), /Date \(UTC\)/);
  assert.equal(app.graph().segments.length, 3);
});

for (const platform of /** @type {const} */ (["ios", "android"])) {
  await scenario(`Trend connects actual date positions and resizes on ${platform}`, {
    initialSession: true, platform, trafficProfile: "detailed",
    trend: () => [
      { date: "2026-10-22", page_views: 9, unique_visitors: 8 },
      { date: "2026-10-19", page_views: 0, unique_visitors: 0 },
      { date: "2026-10-20", page_views: 2, unique_visitors: 2 },
    ],
  }, async app => {
    await app.press("Traffic");
    assert.deepEqual(app.trend().map(row => row[0]), ["2026-10-19", "2026-10-20", "2026-10-22"]);
    const graph = app.graph();
    assert.deepEqual(graph.points.map(point => point.props.style.left), [-3, 77, 237]);
    assert.deepEqual(graph.points.map(point => point.props.style.top), [157, 117, -3]);
    assert.equal(graph.segments.length, 2);
    for (const segment of graph.segments) {
      assert(Number.isFinite(segment.props.style.width));
      assert(Number.isFinite(parseFloat(segment.props.style.transform[0].rotate)));
    }
    await app.layoutGraph(120);
    assert.deepEqual(app.graph().points.map(point => point.props.style.left), [-3, 37, 117]);
  });
  for (const points of [[{ date: "2026-10-27", page_views: 0, unique_visitors: 0 }], trendPoints.map(point => ({ ...point, page_views: 0, unique_visitors: 0 }))]) {
    await scenario(`Trend shows ${points.length} zero samples on ${platform}`, {
      initialSession: true, platform, trafficProfile: "detailed", trend: () => points,
    }, async app => {
      await app.press("Traffic");
      assert.equal(app.graph().points.length, points.length);
      assert.equal(app.graph().segments.length, points.length - 1);
      assert(app.graph().points.every(point => point.props.style.top === 157));
      if (points.length === 1) assert.equal(app.graph().points[0].props.style.left, 117);
      assert.match(app.text(), /Date \(UTC\)/);
      assert.doesNotMatch(app.text(), /No trend data yet/);
    });
  }
}

for (const fontScale of [2, 3]) await scenario(`Trend reserves axis space at text scale ${fontScale}`, {
  initialSession: true, fontScale, trafficProfile: "detailed", trend: () => trendPoints,
}, async app => {
  await app.press("Traffic");
  const graph = app.graph();
  assert(graph.topMargin >= 16 * fontScale, "top tick stays below the Y axis title");
  assert(graph.plotHeight >= 80 * fontScale, "Y tick labels retain vertical separation");
  assert(graph.dateMargin >= 10 * fontScale, "bottom tick stays above the date labels");
  assert.match(app.text(), /Date \(UTC\)/);
});

await scenario("fresh login survives dashboard failure", { initialSession: false, dashboardFailure: true }, async (app) => {
  await app.signIn();
  app.expectSignedIn();
  assert.match(app.text(), /Request failed with 409/);
  assert.match(app.text(), /Aggregate site/);
  assert.match(app.text(), /Site unavailable/);
});
await scenario("restored session survives dashboard failure", { initialSession: true, dashboardFailure: true }, async (app) => {
  app.expectSignedIn();
  assert.match(app.text(), /Aggregate site/);
  assert.match(app.text(), /Request failed with 409/);
});
await scenario("aggregate dashboard skips unavailable metrics", { initialSession: false }, async (app) => {
  await app.signIn();
  app.expectSignedIn();
  assert.match(app.text(), /Aggregate site/);
  assert.doesNotMatch(app.text(), /Request failed|Site unavailable/);
  assert.equal(app.requests.some((path) => /\/(attribution|engagement|devices|locations)$/.test(path)), false);
});
await scenario("authentication rejection stays signed out", { initialSession: false, rejectLogin: true }, async (app) => {
  await app.signIn();
  assert.match(app.text(), /Sign in with Google/);
  assert.doesNotMatch(app.text(), /Sign out/);
  assert.match(app.text(), /Request failed with 401/);
  assert.equal(app.requests.includes("/api/sites"), false);
});
await scenario("site discovery failure stays authenticated", { initialSession: true, sitesFailure: true }, async (app) => {
  app.expectSignedIn();
  assert.match(app.text(), /Sites unavailable/);
  assert.doesNotMatch(app.text(), /No sites/);
});
await scenario("late dashboard data cannot replace another selected site", { initialSession: true, deferDashboard: true }, async app => {
  app.expectSignedIn(); await app.press("Other site");
  assert.match(app.text(), /Requests 23/);
  await app.press("Statistics"); assert.match(app.text(), /Visits ↓ 35/);
  await app.release(); assert.match(app.text(), /Visits ↓ 35/);
  await app.press("Dashboard");
  assert.match(app.text(), /Requests 23/); assert.doesNotMatch(app.text(), /Requests 12/);
});
await scenario("late site discovery cannot replace another selected site", { initialSession: true, deferSites: true }, async app => {
  app.expectSignedIn(); await app.refresh(); await app.press("Other site");
  assert.match(app.text(), /Requests 23/);
  await app.press("Statistics"); assert.match(app.text(), /Visits ↓ 35/);
  await app.release(); assert.match(app.text(), /Visits ↓ 35/);
  await app.press("Dashboard");
  assert.match(app.text(), /Requests 23/); assert.doesNotMatch(app.text(), /Requests 12/);
});
await scenario("portfolio failure stays on Statistics and preserves the site dashboard", { initialSession: true, portfolioFailure: true }, async app => {
  assert.match(app.text(), /Requests 12/);
  await app.press("Statistics");
  assert.match(app.text(), /Request failed with 500/);
  assert.match(app.text(), /All-sites report data unavailable/);
  await app.press("Dashboard"); assert.match(app.text(), /Requests 12/);
});
await scenario("late portfolio data cannot replace a new session's reports", { initialSession: true, deferPortfolio: true }, async app => {
  await app.press("Statistics");
  await app.press("Dashboard");
  await app.press("Account menu"); await app.press("Settings"); await app.press("Sign out");
  app.setAccount({ email:"zoe@example.com", name:"Zoe", role:"user" });
  await app.signIn(); await app.press("Statistics"); assert.match(app.text(), /Visits ↓ 58/);
  await app.release(); assert.match(app.text(), /Visits ↓ 58/); assert.doesNotMatch(app.text(), /Visits ↓ 35/);
});
await scenario("late portfolio completion cannot enable sign-in during a newer Google prompt", { initialSession: true, deferPortfolio: true }, async app => {
  await app.press("Statistics"); await app.press("Dashboard");
  await app.press("Account menu"); await app.press("Settings"); await app.press("Sign out");
  await app.startPendingSignIn(); app.expectSignInPending();
  await app.release(); app.expectSignInPending();
  await app.completeSignIn(); app.expectSignedIn();
  await app.press("Statistics"); assert.match(app.text(), /Visits ↓ 58/); assert.doesNotMatch(app.text(), /Visits ↓ 35/);
});

let currentFaviconURL = `/api/sites/${site.id}/favicon?v=1`;
for (const faviconFormat of /** @type {const} */ (["png", "svg", "ico"])) await scenario(`site badges show a collected ${faviconFormat} favicon without another text row`, {
  initialSession: true, faviconFormat, siteList: () => [{ ...site, favicon_url: `/api/sites/${site.id}/favicon?v=1` }],
}, async app => {
  assert(app.requests.includes(`/api/sites/${site.id}/favicon`));
  await app.waitFor(() => Boolean(app.siteIcon("Aggregate site")));
  const icon = app.siteIcon("Aggregate site");
  assert(icon);
  assert.match(icon, /^data:image\//);
  assert.equal(app.siteIconDecorative("Aggregate site"), true);
  assert(app.selected("Aggregate site"));
  await app.press("Find sites"); await app.type("Filter sites", "aggregate");
  assert.equal(app.siteIcon("Aggregate site"), icon);
});

await scenario("site badges keep their text when a favicon fails and load a changed favicon URL", {
  initialSession: true, faviconFormat: "png", siteList: () => [{ ...site, favicon_url: currentFaviconURL }],
}, async app => {
  await app.waitFor(() => Boolean(app.siteIcon("Aggregate site")));
  await app.siteIconError("Aggregate site");
  assert.equal(app.siteIcon("Aggregate site"), null);
  assert(app.buttonText("Aggregate site").includes("Aggregate site"));
  currentFaviconURL = `/api/sites/${site.id}/favicon?v=2`;
  await app.refresh();
  await app.waitFor(() => Boolean(app.siteIcon("Aggregate site")));
});

await scenario("site badges omit absent and failed favicon images", {
  initialSession: true, faviconFailure: true, siteList: () => [{ ...site, favicon_url: "" }, { ...site, id: "other-site", name: "Other site", favicon_url: "/api/sites/other-site/favicon?ts=1" }],
}, async app => {
  assert(!app.requests.includes(`/api/sites/${site.id}/favicon`));
  assert.equal(app.siteIcon("Aggregate site"), null);
  assert.equal(app.siteIcon("Other site"), null);
  await app.press("Other site");
  assert(app.selected("Other site"));
});

await scenario("site favicons retry on foreground return and reset across accounts", {
  initialSession: true, siteList: () => [{ ...site, favicon_url: "/api/sites/aggregate-site/favicon?ts=1" }],
}, async app => {
  await app.siteIconError("Aggregate site");
  assert.equal(app.siteIcon("Aggregate site"), null);
  await app.system("light", true);
  await app.waitFor(() => Boolean(app.siteIcon("Aggregate site")));
  const before = app.requests.filter(path => path.endsWith("/favicon")).length;
  app.setAccount({email:"new@example.com",name:"New owner",role:"admin"});
  await app.refresh();
  await app.waitFor(() => Boolean(app.siteIcon("Aggregate site")));
  assert(app.requests.filter(path => path.endsWith("/favicon")).length > before);
});

console.log(`${scenarioCount} mobile app flow checks passed`);

/** @typedef {{ label: string, x: number, width: number }} SiteCardFrame */
/** @typedef {{ x: number, animated: boolean }} SiteStripScrollRequest */

/**
 * @typedef {{
 *   siteCardWidth: (label: string) => number,
 *   siteStripChevrons: () => string[],
 *   siteStripGutters: () => (string | null)[],
 *   siteStripScrollRequests: () => SiteStripScrollRequest[],
 *   layoutSiteStrip: (viewportWidth: number, contentWidth: number, cards?: SiteCardFrame[]) => Promise<void>,
 *   scrollSiteStrip: (x: number, viewportWidth: number, contentWidth: number) => Promise<void>,
 * }} SiteStripHarness
 */

/**
 * @param {string} name
 * @param {{ initialSession: boolean, portfolioReport?: StatisticsFixture, fontScale?: number, direction?: "ltr" | "rtl", locationReport?: LocationReportFixture, uniqueTraffic?: boolean, invalidLocationMetadata?: boolean, platform?: "ios"|"android", logoutFailure?: boolean, multipleSites?: boolean, siteList?: () => Array<typeof site>, intervalCounts?: Record<string,number>, faviconFailure?: boolean, faviconFormat?: "png" | "svg" | "ico", emptySites?: boolean, avatarMode?: "refresh" | "expired" | "failed" | "invalid" | "oversized" | "conversion" | "conversion-throw" | "octet-stream", failFirstWrite?: boolean, account?: import("../src/types").Account, systemTheme?: "light" | "dark", storedTheme?: string, storageFailure?: boolean, readFailure?: boolean, holdWrites?: boolean, trafficProfile?: "detailed" | "aggregate", trend?: (siteID: string, interval: string) => TrendPoint[], recentVisits?: import("../src/types").VisitLogEntry[], dashboardFailure?: boolean, rejectLogin?: boolean, sitesFailure?: boolean, deferDashboard?: boolean, deferSites?: boolean, portfolioFailure?: boolean, deferPortfolio?: boolean }} options
 * @param {(app: { signIn: (waitFor?: "idle" | "heldResponse") => Promise<void>, startPendingSignIn: () => Promise<void>, completeSignIn: () => Promise<void>, expectSignInPending: () => void, press: (label: string, waitFor?: "idle" | "heldResponse", touch?: {locationX:number,locationY:number}) => Promise<void>, refresh: () => Promise<void>, release: () => Promise<void>, expectSignedIn: () => void, text: () => string, requests: string[], requestURLs: string[], buttonLabels: () => string[], accessibleLabels: () => string[], openedURLs: string[], linkStyle: (label: string) => { fontSize: number; minHeight: number }, mapGeometry: () => {width:number|string,aspectRatio:number,centered:boolean}, mapMarkerSizes: () => number[], layoutMap: (width:number) => Promise<void>, failLocationMap: () => Promise<void>, locationMap: () => {uri:string,svg:string,label:string,aspectRatio:number}|null, homeIcon: () => number | undefined, statisticsBesideAvatar: () => boolean, layoutStatisticsTotals: (summaryWidth: number, valueWidth: number) => Promise<string>, statisticsSiteDirection: (label: string) => string, synchronizeStatistics: () => Promise<void>, type: (label:string,value:string) => Promise<void>, inputValue: (label:string) => string|null, expanded: (label:string) => boolean, keyboardDismissals: () => number, lastInterval: () => string, background: () => string, selected: (label:string) => boolean, storedTheme: () => string | undefined, system: (scheme: "light" | "dark", foreground?: boolean) => Promise<void>, remount: () => Promise<void>, recoverPhoto: () => void, holdNextPhoto: () => void, releasePhoto: () => Promise<void>, recoverStorage: () => void, releaseWrite: () => Promise<void>, trend: () => string[][], graph: () => {yLabel:string, topMargin:number, plotHeight:number, dateMargin:number, segments: import("react-test-renderer").ReactTestInstance[], points: import("react-test-renderer").ReactTestInstance[]}, layoutGraph: (width:number) => Promise<void>, bar: (label:string) => {value:string,width:string}|null, waitFor: (predicate: () => boolean) => Promise<void>, imageUris: () => string[], siteIcon: (label: string) => string | null, siteIconDecorative: (label: string) => boolean, siteIconError: (label: string) => Promise<void>, siteFilterInline: () => boolean, avatarEvent: (event: "load" | "error") => Promise<void>, avatarCallback: (event: "load" | "error") => () => void, setAccount: (account: import("../src/types").Account) => void, back: () => Promise<void>, buttonText: (label:string) => string, buttonValue: (label:string) => string | undefined, focused: () => string, nativeAppearance: () => string, statusBarStyle: () => string } & SiteStripHarness) => Promise<void>} check
 */
async function scenario(name, options, check) {
  let authenticated = options.initialSession;
  let avatarMode = options.avatarMode;
  let holdNextPhoto = false;
  /** @type {(() => void) | undefined} */ let releasePhoto;
  let currentAccount = options.account ?? account;
  let lastInterval = "";
  let pendingAvatarRequests = 0;
  let imageRequestCount = 0;
  let allocatedImageBlobs = 0;
  let closedImageBlobs = 0;
  /** @type {Device} */
  const device = { direction: options.direction ?? "ltr", fontScale: options.fontScale ?? 1, storage: new Map(), scheme: options.systemTheme ?? "light", listeners: new Set(), foreground: new Set(), readFailure: options.readFailure ?? false, writeFailure: options.storageFailure ?? false, holdWrites: options.holdWrites ?? false, pendingWrites: [], failFirstWrite: options.failFirstWrite ?? false, writeCount: 0, back: new Set(), platform:options.platform ?? "ios", tags:new Map(), focused:[], nativeOverride: null, keyboardDismissals: 0, appState: "active", openedURLs: [], imageReadFailure: avatarMode === "conversion" ? "callback" : avatarMode === "conversion-throw" ? "throw" : "none" };
  if (options.storedTheme !== undefined) device.storage.set("loopaware.mobile.theme", options.storedTheme);
  const visibleSite = { ...site, traffic_profile: options.trafficProfile ?? "aggregate" };
  /** @type {string[]} */
  const requests = [];
  /** @type {string[]} */
  const requestURLs = [];
  let releaseResponse = () => {};
  let deferred = options.deferDashboard || options.deferPortfolio;
  let responseHeld = false;
  let responseConsumed = () => {};
  const consumed = new Promise(resolve => { responseConsumed = () => resolve(undefined); });
  /** @type {typeof fetch} */
  const fetcher = async (input, init) => {
    const path = new URL(String(input)).pathname;
    const deferredRequest = (options.deferSites && path === "/api/sites" && requests.filter(value => value === path).length === 1)
      || (options.deferDashboard && path === `/api/sites/${site.id}/visits/stats`)
      || (options.deferPortfolio && path === "/api/reports/traffic/portfolio" && !requests.includes(path));
    const imageRequest = path.endsWith("/favicon") || path === "/api/me/avatar" || String(input) === "https://example.com/avatar.png";
    const holdPhoto = imageRequest && holdNextPhoto;
    if (holdPhoto) holdNextPhoto = false;
    if (imageRequest) {
      assert.equal(init?.credentials, String(input) === "https://example.com/avatar.png" ? "omit" : "include");
      assert.equal(init?.cache, "no-store");
    }
    const trackedImageRequest = imageRequest || path === "/auth/refresh";
    if (trackedImageRequest) pendingAvatarRequests++;
    let response;
    try { response = await fetch(String(input) === "https://example.com/avatar.png" ? `${origin}/external-avatar` : input, holdPhoto ? { ...init, signal: undefined } : init); }
    finally { if (trackedImageRequest) pendingAvatarRequests--; }
    if (imageRequest) {
      const readBlob = response.blob.bind(response);
      response.blob = async () => {
        const blob = await readBlob(); allocatedImageBlobs++;
        return Object.assign(blob, { close() { closedImageBlobs++; } });
      };
    }
    if (deferredRequest) {
      const readJSON = response.json.bind(response);
      response.json = async () => {
        const data = await readJSON();
        responseConsumed();
        return data;
      };
    }
    if (holdPhoto) await new Promise(resolve => { releasePhoto = () => resolve(undefined); });
    return response;
  };
  const server = createServer((request, response) => {
    const requestURL = new URL(request.url || "/", "http://localhost");
    const path = requestURL.pathname;
    if (path.endsWith("/favicon")) {
      requests.push(path); requestURLs.push(requestURL.href);
      if (options.faviconFailure) { response.writeHead(503); response.end(); return; }
      response.writeHead(200, {"Content-Type": {png:"image/png",svg:"image/svg+xml",ico:"image/x-icon"}[options.faviconFormat || "png"]});
      response.end(Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jC5kAAAAASUVORK5CYII=", "base64")); return;
    }
    if (path === "/api/me/avatar" || path === "/external-avatar") {
      requests.push(path); requestURLs.push(requestURL.href);
      imageRequestCount++;
      if (avatarMode === "expired" || (avatarMode === "refresh" && imageRequestCount === 1)) {
        response.writeHead(401, {"Content-Type":"application/json"}); response.end('{"error":"unauthorized"}'); return;
      }
      if (avatarMode === "failed") { response.writeHead(503); response.end(); return; }
      if (avatarMode === "invalid") { response.writeHead(200, {"Content-Type":"text/html"}); response.end("invalid image"); return; }
      if (avatarMode === "oversized") { response.writeHead(200, {"Content-Type":"image/png"}); response.end(Buffer.alloc((1 << 20) + 1)); return; }
      response.writeHead(200, {"Content-Type": avatarMode === "octet-stream" ? "application/octet-stream" : "image/png", "Cache-Control":"no-cache"});
      response.end(Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jC5kAAAAASUVORK5CYII=", "base64"));
      return;
    }
    const interval = requestURL.searchParams.get("interval") || "30days";
    const uniqueOrder = requestURL.searchParams.get("sort") === "unique_visitors";
    const ranked = (/** @type {"path"|"value"|"device_type"} */ key, /** @type {string} */ reach, /** @type {string} */ busy) => {
      const rows = [{[key]:busy,visit_count:20,unique_visitor_count:1},{[key]:reach,visit_count:3,unique_visitor_count:3}];
      return uniqueOrder ? rows.reverse() : rows;
    };
    requests.push(path);
    requestURLs.push(requestURL.href);
    const visitCount = options.intervalCounts ? options.intervalCounts[interval] + (path.includes("other-site") ? 100 : 0) : path.includes("other-site") ? 23 : 12;
    if (path.endsWith("/visits/stats")) lastInterval = interval;
    let status = 200;
    /** @type {unknown} */
    let payload;
    switch (path) {
      case "/api/me": status = authenticated ? 200 : 401; payload = authenticated ? currentAccount : { error: "unauthorized" }; break;
      case "/auth/refresh": status = avatarMode === "refresh" ? 200 : 401; payload = status === 200 ? {} : { error: "missing_session" }; break;
      case "/auth/nonce": payload = { nonce: "issued-nonce" }; break;
      case "/auth/google/native/config":
        payload = { clients: [{ platform: "ios", client_id: "ios-client", redirect_uris: ["loopaware:/oauth"] }], authorization_endpoint: "https://accounts.example/auth", token_endpoint: "https://accounts.example/token", scopes: ["openid"] }; break;
      case "/auth/google/native":
        assert.equal(request.headers["x-tauth-tenant"], "loopaware");
        authenticated = !options.rejectLogin;
        status = authenticated ? 200 : 401; payload = authenticated ? currentAccount : { error: "invalid_google_token" }; break;
      case "/auth/logout": status = options.logoutFailure ? 500 : 200; if (!options.logoutFailure) authenticated = false; payload = options.logoutFailure ? {error:"logout_failed"} : {}; break;
      case "/api/sites": status = options.sitesFailure ? 500 : 200; payload = options.sitesFailure ? { error: "query_failed" } : { sites: options.siteList ? options.siteList() : options.emptySites ? [] : options.deferDashboard || options.deferSites || options.deferPortfolio || options.trend || options.multipleSites ? [visibleSite, { ...visibleSite, id: "other-site", name: "Other site", allowed_origin:"https://other.example", access_role: "team_member" }] : [visibleSite] }; break;
      case "/api/reports/traffic/portfolio/reports": payload = { reports: [], available_sites: [] }; break;
      case "/api/reports/traffic/portfolio": {
        status = options.portfolioFailure ? 500 : 200;
        const report = options.portfolioReport ?? { scope: "visible", site_count: 2, visit_count: requests.filter(value => value === path).length === 1 ? 35 : 58, unique_visitor_count: 5, trend: [], sites: options.emptySites ? [] : [
          {site_id:site.id,site_name:site.name,visit_count:12,unique_visitor_count:0},
          {site_id:"other-site",site_name:"Other site",visit_count:23,unique_visitor_count:5},
        ] };
        payload = options.portfolioFailure ? { error: "query_failed" } : { ...report, days: Number(requestURL.searchParams.get("days")) };
        break;
      }
      case "/api/reports/traffic/portfolio/schedule": payload = null; break;
      default:
        if (options.trafficProfile === "detailed" && path.endsWith("/visits/locations")) {
          const point = options.intervalCounts ? edgePoint({ ...locationPoints[0], label: `Place ${interval}`, visit_count: visitCount, unique_visitor_count: visitCount }) : null;
          const locations = options.invalidLocationMetadata ? [{ ...regionForPoint(locationPoints[0], "California, United States"), source: undefined }]
            : point ? [regionForPoint(point, "California, United States")] : [];
          payload = { site_id: path.split("/")[3], interval, limit: 10, locations,
            country_totals: point ? [{ country: point.country, label: "United States", visit_count: visitCount, unique_visitor_count: visitCount }] : [],
            points: point ? [point] : [], uses_ip_geolocation: false, ...options.locationReport,
          };
        } else if (options.trafficProfile === "detailed" && /\/visits\/(attribution|engagement|devices)$/.test(path)) {
          payload = {
            sources: options.uniqueTraffic ? ranked("value","reach-source","busy-source") : options.intervalCounts ? [{value:`source-${interval}`,visit_count:visitCount,unique_visitor_count:visitCount}] : [], mediums: [], campaigns: [], device_types: options.uniqueTraffic ? ranked("device_type","mobile","desktop") : options.intervalCounts ? [{device_type:"mobile",visit_count:visitCount,unique_visitor_count:visitCount}] : [], top_resolutions: [], top_viewports: [],
            tracked_visitor_count: 8, returning_visitor_count: 2, returning_visitor_rate: 0.25, average_pages_per_visitor: 1.5,
            depth_distribution: {}, observed_time_distribution: {},
          };
        } else if (/\/visits\/(attribution|engagement|devices|locations)$/.test(path) || (options.dashboardFailure && path.endsWith("/visits/stats"))) {
          status = 409; payload = { error: "metric_unavailable", traffic_profile: "aggregate" };
        } else if (path.endsWith("/visits/stats")) {
          payload = { site_id: path.split("/")[3], interval, traffic_profile: visibleSite.traffic_profile, visit_count: visitCount, unique_visitor_count: options.trafficProfile === "detailed" ? options.intervalCounts ? visitCount : 8 : null, top_pages: options.uniqueTraffic ? ranked("path","/reach","/busy") : options.intervalCounts ? [{path:`/page-${interval}`,visit_count:visitCount,unique_visitor_count:visitCount}] : null, recent_visits: options.recentVisits ?? null };
        } else if (path.endsWith("/visits/trend")) {
          payload = { site_id: path.split("/")[3], interval, trend: options.trend ? options.trend(path.split("/")[3], interval) : [] };
        } else {
          const field = { messages: "messages", subscribers: "subscribers", issues: "issues", "mobile-apps": "mobile_apps", team: "team_members" }[path.split("/").at(-1) || ""];
          payload = field ? { [field]: [] } : null;
        }
    }
    const send = () => {
      response.writeHead(status, { "Content-Type": "application/json" });
      response.end(JSON.stringify(payload));
    };
    if ((options.deferSites && path === "/api/sites" && requests.filter(value => value === path).length === 2)
      || (options.deferDashboard && path === `/api/sites/${site.id}/visits/stats`)
      || (options.deferPortfolio && path === "/api/reports/traffic/portfolio" && requests.filter(value => value === path).length === 1)) {
      responseHeld = true;
      releaseResponse = send;
    } else send();
  });
  await new Promise(resolve => server.listen(0, "127.0.0.1", () => resolve(undefined)));
  const address = server.address();
  assert(address && typeof address === "object");
  const origin = `http://127.0.0.1:${address.port}`;
  /** @type {() => Promise<unknown>} */
  let prompt = async () => undefined;
  let completePrompt = () => {};
  const { App, assetLoads, runStatisticsSync } = loadApp(origin, fetcher, () => prompt(), device);
  /** @type {SiteStripScrollRequest[]} */
  const siteStripScrollRequests = [];
  /** @type {import("react-test-renderer").ReactTestRenderer | undefined} */
  let renderer;
  function tree() { assert(renderer); return renderer; }
  function createApp() {
    return create(React.createElement(App), { createNodeMock(element) {
      const tag=device.tags.size+1;
      const props = /** @type {{accessibilityRole?:string,accessibilityLabel?:string,children?:React.ReactNode,horizontal?:boolean,keyboardShouldPersistTaps?:string}} */ (element.props);
      device.tags.set(tag, `${props.accessibilityRole ?? "text"}:${props.accessibilityLabel ?? textContent(props.children)}`);
      return {
        tag,
        scrollTo(/** @type {SiteStripScrollRequest} */ request) {
          if (props.horizontal && props.keyboardShouldPersistTaps === "handled") siteStripScrollRequests.push(request);
        },
        focus() { device.focused.push(`${props.accessibilityRole ?? "text"}:${props.accessibilityLabel ?? ""}`); },
      };
    } });
  }
  try {
    await act(async () => { renderer = createApp(); });
    await settle();
    const text = () => textContent(tree().toJSON());
    /** @param {string} label */
    function findButton(label) {
      return tree().root.findAll(node => String(node.type) === "Pressable" && (node.props.accessibilityLabel === label || textContent(node.props.children).includes(label)))[0];
    }
    function siteStrip() {
      const strip = tree().root.findAll(node => String(node.type) === "ScrollView" && node.props.horizontal
        && node.findAll(child => String(child.type) === "Pressable" && child.props.accessibilityRole === "button").length > 0)[0];
      assert(strip, `${name}: horizontal site strip`);
      return strip;
    }
    /** @param {string} label @param {"idle" | "heldResponse"} waitFor @param {{locationX:number,locationY:number}} [touch] */
    async function press(label, waitFor = "idle", touch) {
      deferred = waitFor === "heldResponse" || Boolean(options.deferPortfolio && label === "Statistics" && !requests.includes("/api/reports/traffic/portfolio"));
      const button = findButton(label);
      assert(button, `${name}: ${label}`);
      assert.notEqual(button.props.disabled, true, `${name}: ${label} is disabled`);
      // Site selection events start an asynchronous load without returning its promise.
      await act(async () => { button.props.onPress(touch && { nativeEvent: touch }); });
      await settle();
    }
    /** @param {"load" | "error"} event */
    function avatarCallback(event) {
      const image = tree().root.findAll(node => String(node.type) === "Image" && node.props.source?.uri)[0];
      assert(image, `${name}: account image`);
      const callback = image.props[event === "load" ? "onLoad" : "onError"];
      assert.equal(typeof callback, "function", `${name}: native image ${event} callback`);
      return /** @type {() => void} */ (callback);
    }
    await check({
      text, requests, requestURLs, buttonLabels: () => tree().root.findAll(node => String(node.type) === "Pressable").map(node => node.props.accessibilityLabel ?? textContent(node.props.children)),
      accessibleLabels: () => tree().root.findAll(node => String(node.type) === "View" && node.props.accessible).map(node => node.props.accessibilityLabel),
      openedURLs: device.openedURLs,
      linkStyle(label) {
        const link = findButton(label);
        assert.equal(link?.props.accessibilityRole, "link");
        const text = link?.findAll(node => String(node.type) === "Text")[0];
        assert(text);
        return { fontSize: text.props.style.fontSize, minHeight: link?.props.style.minHeight };
      },
      mapGeometry() {
        const frame = tree().root.findAll(node => node.props.testID === "location-map-frame")[0];
        const canvas = tree().root.findAll(node => node.props.testID === "location-map-canvas")[0];
        assert(frame && canvas);
        const style = Array.isArray(canvas.props.style) ? Object.assign({}, ...canvas.props.style.filter(Boolean)) : canvas.props.style;
        return {width:style.width,aspectRatio:style.aspectRatio,centered:frame.props.style.alignItems === "center"};
      },
      mapMarkerSizes() { return tree().root.findAll(node => String(node.type) === "Pressable" && String(node.props.accessibilityLabel).startsWith("Show ") && String(node.props.accessibilityLabel).endsWith(" on map")).map(node => node.props.style[0].width); },
      async layoutMap(width) {
        const frame = tree().root.findAll(node => node.props.testID === "location-map-frame")[0];
        assert(frame);
        await act(async () => frame.props.onLayout({nativeEvent:{layout:{width,height:width/2.4,x:0,y:0}}}));
        await settle();
      },
      async synchronizeStatistics() { await act(async () => runStatisticsSync()); await settle(); },
      async failLocationMap() {
        const map = tree().root.findAll(node => String(node.type) === "FaviconImage" && String(node.props.accessibilityLabel).startsWith("Visitor location map"))[0];
        assert(map); await act(async () => map.props.onError());
      },
      locationMap() {
        const map = tree().root.findAll(node => String(node.type) === "FaviconImage" && String(node.props.accessibilityLabel).startsWith("Visitor location map"))[0];
        return map ? {uri:map.props.source.uri,svg:map.props.source.uri.includes(";base64,") ? Buffer.from(map.props.source.uri.split(",")[1], "base64").toString("utf8") : decodeURIComponent(map.props.source.uri.split(",")[1]),label:map.props.accessibilityLabel,aspectRatio:map.props.style.aspectRatio} : null;
      },
      statisticsBesideAvatar() {
        const statistics = findButton("Statistics") ?? findButton("Dashboard");
        const avatar = findButton("Account menu");
        if (!statistics?.parent || statistics.parent !== avatar?.parent) return false;
        const controls = statistics.parent.findAll(node => String(node.type) === "Pressable");
        return controls.indexOf(statistics) + 1 === controls.indexOf(avatar);
      },
      async layoutStatisticsTotals(summaryWidth, valueWidth) {
        const summary = tree().root.findByProps({ testID: "statistics-totals" });
        await act(async () => summary.props.onLayout?.({ nativeEvent: { layout: { width: summaryWidth } } }));
        const probe = tree().root.findAll(node => String(node.type) === "Text" && node.props.testID === "statistics-total-probe")[0];
        if (probe) await act(async () => probe.props.onTextLayout({ nativeEvent: { lines: [{ width: valueWidth }] } }));
        const layout = Object.assign({}, ...summary.props.style.filter(Boolean));
        return layout.flexDirection ?? "column";
      },
      statisticsSiteDirection(label) {
        const row = findButton(label)?.findAll(node => String(node.type) === "View")[0];
        assert(row, `${name}: report row ${label}`);
        const styles = row.props.style;
        const layout = Array.isArray(styles) ? Object.assign({}, ...styles.filter(Boolean)) : styles;
        return layout.flexDirection ?? "column";
      },
      async type(label,value) { const input=tree().root.findAll(node => String(node.type) === "TextInput" && node.props.accessibilityLabel === label)[0]; assert(input,`${name}: ${label}`); await act(async()=>{input.props.onChangeText(value);}); await settle(); },
      inputValue(label) { return tree().root.findAll(node => String(node.type) === "TextInput" && node.props.accessibilityLabel === label)[0]?.props.value ?? null; },
      expanded(label) { return findButton(label)?.props.accessibilityState?.expanded === true; },
      keyboardDismissals() { return device.keyboardDismissals; }, lastInterval: () => lastInterval,
      background() { return tree().root.findAll(node => String(node.type) === "SafeAreaView")[0].props.style.backgroundColor; },
      selected(label) { return findButton(label)?.props.accessibilityState?.selected === true; },
      storedTheme() { return device.storage.get("loopaware.mobile.theme"); },
      nativeAppearance() { return device.nativeOverride ?? "unspecified"; },
      focused() { return device.focused.at(-1) ?? ""; },
      statusBarStyle() { return tree().root.findAll(node => String(node.type) === "StatusBar")[0].props.style; },
      buttonText(label) { const button = findButton(label); assert(button); return textContent(button.findAll(node => String(node.type) === "Text").map(node => node.props.children)); },
      buttonValue(label) { return findButton(label)?.props.accessibilityValue?.text; },
      async back() { await act(async () => { const modal=tree().root.findAll(node => String(node.type) === "Modal" && node.props.visible)[0]; if (modal) modal.props.onRequestClose(); else for (const callback of device.back) callback(); }); await settle(); },
      homeIcon() { return findButton("Dashboard")?.findAll(node => String(node.type) === "FaviconImage")[0]?.props.source; },
      siteIcon(label) { return findButton(label)?.findAll(node => String(node.type) === "FaviconImage")[0]?.props.source?.uri ?? null; },
      siteIconDecorative(label) { return findButton(label)?.findAll(node => String(node.type) === "FaviconImage")[0]?.props.accessible === false; },
      async siteIconError(label) { await waitFor(() => Boolean(findButton(label)?.findAll(node => String(node.type) === "FaviconImage")[0])); const icon = findButton(label)?.findAll(node => String(node.type) === "FaviconImage")[0]; assert(icon); await act(async () => icon.props.onError()); await settle(); },
      siteCardWidth(label) {
        const button = findButton(label);
        assert(button, `${name}: ${label}`);
        return Object.assign({}, ...button.props.style).width;
      },
      siteStripChevrons() {
        return ["left", "right"].filter(direction => tree().root.findAll(node => node.props.testID === `site-strip-${direction}`).length > 0);
      },
      siteStripGutters() {
        const row = siteStrip().parent;
        assert(row);
        const gutters = row.children.filter(child => typeof child !== "string")
          .filter(child => child.props.pointerEvents === "none");
        assert.equal(gutters.length, 2);
        if (device.direction === "rtl") gutters.reverse();
        return gutters.map(gutter => {
          const indicator = gutter.findAll(node => ["site-strip-left", "site-strip-right"].includes(node.props.testID))[0];
          return indicator?.props.testID.slice("site-strip-".length) ?? null;
        });
      },
      siteStripScrollRequests() { return siteStripScrollRequests; },
      async layoutSiteStrip(viewportWidth, contentWidth, cards = []) {
        const strip = siteStrip();
        assert.equal(typeof strip.props.onLayout, "function", "the strip measures its viewport");
        assert.equal(typeof strip.props.onContentSizeChange, "function", "the strip measures its content");
        await act(async () => {
          strip.props.onLayout({ nativeEvent: { layout: { width: viewportWidth } } });
          strip.props.onContentSizeChange(contentWidth, 82);
          for (const { label, x, width } of cards) {
            const card = findButton(label);
            assert(card, `${name}: ${label}`);
            card.props.onLayout({ nativeEvent: { layout: { x, width, y: 0, height: 82 } } });
          }
        });
      },
      async scrollSiteStrip(x, viewportWidth, contentWidth) {
        const strip = siteStrip();
        await act(async () => strip.props.onScroll({ nativeEvent: {
          contentOffset: { x, y: 0 }, layoutMeasurement: { width: viewportWidth }, contentSize: { width: contentWidth },
        } }));
      },
      siteFilterInline() {
        const input = tree().root.findAll(node => String(node.type) === "TextInput" && node.props.accessibilityLabel === "Filter sites")[0];
        const row = input?.parent?.parent;
        return row?.props.style?.flexDirection === "row"
          && row.findAll(node => String(node.type) === "Text" && node.props.children === "Sites").length === 1
          && row.findAll(node => String(node.type) === "Pressable" && node.props.accessibilityLabel === "Find sites").length === 1;
      },
      avatarCallback,
      async avatarEvent(event) { await waitFor(() => tree().root.findAll(node => String(node.type) === "Image" && node.props.source?.uri).length > 0); const callback = avatarCallback(event); await act(async () => callback()); await settle(); },
      setAccount(account) { currentAccount = account; },
      trend() {
        return tree().root.findAll(node => String(node.type) === "View" && node.props.testID === "trend-point").map(node => {
          const [date, views, unique] = node.props.accessibilityLabel.split(", ");
          return [date, views.split(" ")[0], unique ? unique.split(" ")[0] : "Unavailable"];
        });
      },
      async layoutGraph(width) {
        const plot = tree().root.findAll(node => String(node.type) === "View" && node.props.testID === "trend-plot")[0];
        assert(plot);
        await act(async () => plot.props.onLayout({ nativeEvent: { layout: { width } } }));
      },
      graph() {
        const graph = tree().root.findAll(node => String(node.type) === "View" && node.props.testID === "traffic-trend-graph")[0];
        assert(graph, "traffic line graph is rendered");
        const plot = graph.findAll(node => String(node.type) === "View" && node.props.testID === "trend-plot")[0];
        assert(plot?.parent?.parent);
        return { topMargin: plot.parent.parent.props.style.marginTop, plotHeight: plot.props.style.height, dateMargin: plot.parent.findAll(node => String(node.type) === "View" && typeof node.props.style?.marginTop === "number")[0].props.style.marginTop, yLabel: graph.props.accessibilityLabel, segments: graph.findAll(node => String(node.type) === "View" && node.props.testID === "trend-line-segment"), points: graph.findAll(node => String(node.type) === "View" && node.props.testID === "trend-point") };
      },
      bar(label) {
        const row = tree().root.findAll(node => String(node.type) === "View" && node.props.accessibilityLabel === label)[0];
        if (!row) return null;
        const fill = row.findAll(node => String(node.type) === "View" && Array.isArray(node.props.style) && node.props.style.some((/** @type {{width?:string}} */ style) => typeof style?.width === "string"))[0];
        return { value: row.props.accessibilityValue.text, width: fill?.props.style.find((/** @type {{width?:string}} */ style) => typeof style?.width === "string").width };
      },
      waitFor,
      imageUris() { return tree().root.findAll(node => String(node.type) === "Image").map(node => node.props.source?.uri).filter(Boolean); },
      async system(scheme, foreground = false) {
        device.scheme = scheme;
        await act(async () => {
          if (foreground) { device.appState = "background"; for (const notify of device.foreground) notify(); device.appState = "active"; }
          for (const notify of (foreground ? device.foreground : device.listeners)) notify();
        });
        await settle();
      },
      async remount() { await act(async () => { renderer?.unmount(); }); await act(async () => { renderer = createApp(); }); await settle(); },
      recoverPhoto() { avatarMode = undefined; device.imageReadFailure = "none"; },
      holdNextPhoto() { holdNextPhoto = true; },
      async releasePhoto() { assert(releasePhoto); await act(async () => releasePhoto?.()); await settle(); },
      recoverStorage() { device.readFailure = false; device.writeFailure = false; },
      async releaseWrite() { const release = device.pendingWrites.shift(); assert(release); await act(async () => { release(); }); await settle(); },
      press,
      async refresh() {
        deferred = true;
        const control = tree().root.findAll(node => String(node.type) === "ScrollView" && node.props.refreshControl)[0]?.props.refreshControl;
        assert(control);
        await act(async () => { control.props.onRefresh(); });
        await settle();
      },
      async release() {
        deferred = false;
        await act(async () => { releaseResponse(); await consumed; });
        await settle();
      },
      expectSignedIn() { assert(findButton("Account menu"), name); assert.doesNotMatch(text(), /Sign in with Google/, name); },
      expectSignInPending() {
        const button = findButton("Opening Google") || findButton("Sign in with Google");
        assert(button, `${name}: sign-in screen is visible`);
        assert.equal(button.props.disabled, true, `${name}: pending Google login keeps sign-in disabled`);
      },
      async signIn(waitFor = "idle") { await press("Sign in with Google", waitFor); },
      async startPendingSignIn() {
        let promptStarted = () => {};
        const started = new Promise(resolve => { promptStarted = () => resolve(undefined); });
        const pending = new Promise(resolve => { completePrompt = () => resolve(undefined); });
        prompt = () => { promptStarted(); return pending; };
        await press("Sign in with Google");
        await act(async () => { await started; });
      },
      async completeSignIn() {
        await act(async () => { completePrompt(); });
        await settle();
      },
    });
    scenarioCount += 1;
    assert(assetLoads() > 0, `${name}: real screen components rendered`);
  } finally {
    if (renderer) await act(async () => renderer?.unmount());
    server.closeAllConnections();
    await new Promise(resolve => server.close(resolve));
    assert.equal(closedImageBlobs, allocatedImageBlobs, `${name}: release native image bytes`);
  }

  /** @param {() => boolean} predicate */
  async function waitFor(predicate) {
    for (let attempt = 0; attempt < 50; attempt++) {
      if (predicate()) return;
      await act(async () => { await new Promise(resolve => setTimeout(resolve, 10)); });
    }
    assert(predicate(), `${name}: expected UI state did not arrive`);
  }

  async function settle() {
    // Flush real HTTP responses and the React effects they trigger.
    for (let attempt = 0; attempt < 50; attempt++) {
      await act(async () => { await new Promise(resolve => setTimeout(resolve, 10)); });
      await act(async () => { for (const node of tree().root.findAll(node => String(node.type) === "Text" && node.props.onLayout)) node.props.onLayout(); });
      await act(async () => { for (const node of tree().root.findAll(node => String(node.type) === "View" && node.props.testID === "trend-plot")) node.props.onLayout({ nativeEvent: { layout: { width: 240 } } }); });
      if (deferred && responseHeld) return;
      if (pendingAvatarRequests === 0 && !tree().root.findAll(node => String(node.type) === "ActivityIndicator").length) return;
    }
    throw new Error(`${name}: app did not finish loading`);
  }
}

/** @param {unknown} node @returns {string} */
function textContent(node) {
  if (node === null || node === undefined || typeof node === "boolean") return "";
  if (typeof node === "string" || typeof node === "number") return String(node);
  if (Array.isArray(node)) return node.map(textContent).join(" ");
  const element = /** @type {{ children?: unknown, props?: { children?: unknown } }} */ (node);
  return textContent(element.children ?? element.props?.children);
}

/** @typedef {{direction:"ltr"|"rtl",fontScale:number,storage: Map<string,string>, scheme: "light"|"dark", listeners: Set<()=>void>, foreground: Set<()=>void>, readFailure:boolean,writeFailure:boolean,holdWrites:boolean,pendingWrites:Array<()=>void>,failFirstWrite:boolean,writeCount:number,back:Set<()=>boolean>,platform:"ios"|"android",tags:Map<number,string>,focused:string[], nativeOverride:"light"|"dark"|null,keyboardDismissals:number,appState:"active"|"background",openedURLs:string[],imageReadFailure:"none"|"callback"|"throw"}} Device */
/** @param {string} origin @param {typeof fetch} fetcher @param {() => Promise<unknown>} prompt @param {Device} device */
function loadApp(origin, fetcher, prompt, device) {
  let assetLoadCount = 0;
  /** @type {Set<() => void>} */ const synchronizationTimers = new Set();
  const schedule = (/** @type {() => void} */ callback, /** @type {number} */ milliseconds) => {
    if (milliseconds === 30_000) { synchronizationTimers.add(callback); return callback; }
    return setTimeout(callback, milliseconds);
  };
  const cancel = (/** @type {ReturnType<typeof setTimeout> | (() => void)} */ timer) => {
    if (typeof timer === "function") synchronizationTimers.delete(timer); else clearTimeout(timer);
  };
  /** @param {{visible:boolean,onShow:()=>void,onDismiss:()=>void,children:React.ReactNode}} props */
  function NativeModal(props) {
    const previous=React.useRef(false);
    React.useEffect(() => {
      if (props.visible && !previous.current) props.onShow();
      if (!props.visible && previous.current && device.platform === "ios") props.onDismiss();
      previous.current=props.visible;
    }, [props.visible]);
    return props.visible ? React.createElement("Modal", props, props.children) : null;
  }
  const nativeComponents = ["ActivityIndicator", "Image", "Pressable", "RefreshControl", "ScrollView", "Text", "TextInput", "View", "Modal"];
  /** @type {Record<string, unknown>} */
  const mocks = {
    "./assets/icon.png": 1,
    "./assets/bootstrap-house.svg": 2,
    "react-native": { ...Object.fromEntries(nativeComponents.map(name => [name, name])), Platform: { OS: device.platform }, I18nManager: { isRTL: device.direction === "rtl" }, useWindowDimensions: () => ({ width: 375, height: 667, scale: 2, fontScale: device.fontScale }), Keyboard: {dismiss(){device.keyboardDismissals++;}},
      AccessibilityInfo: { setAccessibilityFocus: (/** @type {number} */ tag) => { const label=device.tags.get(tag); assert(label); device.focused.push(label); } },
      findNodeHandle: (/** @type {{tag:number}|null} */ node) => node?.tag ?? null,
      Linking: { async openURL(/** @type {string} */ url) { device.openedURLs.push(url); } },
      Modal: NativeModal,
      BackHandler: { addEventListener: (/** @type {string} */ name, /** @type {()=>boolean} */ callback) => {device.back.add(callback); return {remove(){device.back.delete(callback);}};} },
      Appearance: { getColorScheme: () => device.nativeOverride ?? device.scheme, setColorScheme: (/** @type {"light"|"dark"|"unspecified"} */ value) => {device.nativeOverride=value === "unspecified" ? null : value; for (const notify of device.listeners) notify();}, addChangeListener: (/** @type {()=>void} */ notify) => { device.listeners.add(notify); return {remove(){ device.listeners.delete(notify); }}; } },
      AppState: { get currentState() { return device.appState; }, addEventListener: (/** @type {string} */ event, /** @type {(state:string)=>void} */ callback) => { const notify = () => callback(device.appState); device.foreground.add(notify); return {remove(){ device.foreground.delete(notify); }}; } },
      StyleSheet: { create: (/** @type {unknown} */ value) => value, hairlineWidth: 1 } },
    "react-native-safe-area-context": { SafeAreaProvider: "SafeAreaProvider", SafeAreaView: "SafeAreaView" },
    "expo-status-bar": { StatusBar: "StatusBar" },
    "expo-image": { Image: "FaviconImage" },
    "expo-secure-store": {
      getItemAsync: async (/** @type {string} */ key) => { if (key === "loopaware.mobile.theme" && device.readFailure) throw new Error("controlled-read-failure"); return device.storage.get(key) ?? null; },
      setItemAsync: async (/** @type {string} */ key, /** @type {string} */ value) => {
        if (key === "loopaware.mobile.theme") {
          const write=++device.writeCount;
          if (device.holdWrites) await new Promise(resolve => device.pendingWrites.push(() => resolve(undefined)));
          if (device.writeFailure || (device.failFirstWrite && write === 1)) throw new Error("controlled-write-failure");
        }
        device.storage.set(key, value);
      },
    },
    "expo-constants": { __esModule: true, default: { expoConfig: { extra: { loopAware: { apiBaseUrl: origin, tauthBaseUrl: origin, tauthTenantId: "loopaware" } } } } },
    "expo-crypto": { randomUUID: () => "nonce" },
    "expo-web-browser": { maybeCompleteAuthSession() {} },
    "expo-auth-session": {
      ResponseType: { Code: "code" },
      AuthRequest: class {
        codeVerifier = "pkce-verifier";
        async promptAsync() { await prompt(); return { type: "success", params: { code: "authorization-code" } }; }
      },
      exchangeCodeAsync: async () => ({ idToken: "google-id-token" }),
    },
  };
  /** @type {Map<string, { exports: any }>} */
  const modules = new Map();
  /** @param {string} filename @returns {any} */
  function load(filename) {
    const cached = modules.get(filename);
    if (cached) return cached.exports;
    const module = { exports: {} };
    modules.set(filename, module);
    const compiled = ts.transpileModule(readFileSync(filename, "utf8"), { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022, jsx: ts.JsxEmit.ReactJSX, esModuleInterop: true }, fileName: filename });
    const execute = new Script(`(function(require, module, exports, fetch, requestAnimationFrame, cancelAnimationFrame, FileReader, setTimeout, clearTimeout) { ${compiled.outputText}\n})`, { filename }).runInThisContext();
    execute((/** @type {string} */ name) => {
      if (name === "./assets/icon.png") assetLoadCount += 1;
      if (name in mocks) return mocks[name];
      if (name.startsWith(".")) return load(resolve(dirname(filename), `${name}.ts`));
      return require(name);
    }, module, module.exports, fetcher, (/** @type {()=>void} */ callback) => setTimeout(callback,0), (/** @type {ReturnType<typeof setTimeout>} */ timer) => clearTimeout(timer), class extends ProtocolFileReader { constructor() { super(device.imageReadFailure); } }, schedule, cancel);
    return module.exports;
  }
  return { App: load(resolve(mobileRoot, "App.tsx")).default, assetLoads: () => assetLoadCount, runStatisticsSync() { const callbacks = [...synchronizationTimers]; synchronizationTimers.clear(); for (const callback of callbacks) callback(); } };
}
