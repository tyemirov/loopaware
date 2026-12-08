# Web and mobile dashboards

[Project overview](../README.md)

## Dashboard (`/app`)

The Bootstrap frontend consumes the [HTTP API](api.md). Features include:

- Account Settings modal with avatar, email, role badge, reports, and inactivity controls
- Site creation available to every authenticated user, with an owner email supplied at creation. New site details stay unsaved until the operator selects Create site. The traffic profile stays editable until creation. Edits to existing sites save automatically.
- Site metadata and ownership changes available to site managers. Global administrators also see all sites
- Owner/creator/admin editor for site metadata, with per-site team member emails managed from the Admin dashboard section
- Selected-site traffic report scheduling with recipient selection for only the manager, the whole site team, or checked team members
- Selected-site health monitoring with enablement, target URL, interval, timeout, failure threshold, manual check, and alert-recipient controls
- Widget appearance controls that persist the bubble’s accent color, side (left/right), and bottom offset without code changes
- Widget test page (`/app/widget-test`) that saves bubble side, bottom offset, and accent color automatically and shows saving, saved, and failed states
- Feedback table with human-readable timestamps. New feedback appears through the feedback event stream, and the table reloads after the stream reconnects
- Subscribers panel with per-site subscriber counts, table, spreadsheet-formula-safe CSV export, and a copyable `subscribe.js` snippet
- Section selector tabs ordered as Traffic, Feedback, Subscriptions, Health, LA Sentry, and manager-only Admin tools
- Subscriber deletion via a confirmation modal
- Traffic card with visit and unique visitor counts, recent visits, and a copyable `pixel.js` snippet
- Real-time favicon refresh notifications delivered through the SSE stream
- Sign-out button provided by the shared `mpr-ui`/TAuth shell
- Inactivity prompt appears after the configured delay (defaults to 60 seconds) and logs out automatically after the configured timeout (defaults to 120 seconds) if unanswered

Site traffic emails support daily, weekly, and monthly schedules.
A background scheduler refreshes site favicons and sends live dashboard notifications through the favicon SSE stream.

The dashboard automatically redirects unauthenticated visitors to `/login`.

On desktop, the Sites panel fills the visible space between the header and footer with equal margins.
The site list scrolls inside the panel, which stays visible while the selected site's content scrolls.
On narrow screens, Sites appears above the site details.
Traffic is selected when the dashboard opens and when a different site opens.
An explicit tab choice remains selected during background updates and when returning from Reports to the same site.

## Mobile site cards

Swipe the horizontal strip to browse site cards. A chevron appears on each side that has more room to scroll.
The chevrons point toward the available scroll direction in both left-to-right and right-to-left layouts.
Select a card to highlight it and open that site's dashboard below the strip.
The strip brings the selected card into view when the dashboard opens.

Each site card shows the site name, allowed origin, and access role.
Cards widen at larger text sizes up to the width of the strip.
The 16-pixel favicon appears to the left of the name. The mobile client loads it through the authenticated API.

It loads up to four site images at a time and cancels obsolete requests.
Images load again when the app returns to the foreground.
When an image is absent or cannot be shown, the card shows the site name.

## Mobile site filter

Select the search icon on the right of `SITES` to open the site filter.
Enter part of a site name or configured origin between `SITES` and the search icon.
The field uses the same row. The site cards keep their vertical position when the field opens.

Matches update automatically without regard to letter case, including secondary domains.

An empty field shows all authorized site cards. A query without matches shows an explicit empty state.
The filter preserves the selected site and its dashboard when its card is hidden.
The selected site's name appears above the dashboard tabs while the filter hides its card.

Use the clear control to restore all cards and keep the field active.
Select a matching site card to open its dashboard and dismiss the keyboard.
Select the search icon again to close the filter and clear the query.
The query clears when the dashboard view ends, including settings navigation and sign-out.

## Web reports

Select the statistics icon immediately left of the account avatar to open the reports view.
In Reports, this control shows a dashboard icon with the label `Dashboard`.
Select the dashboard icon to open the selected site and tab.
The automatic schedule write completes before the dashboard opens.

The report library keeps custom reports and email schedules.
The header icon provides navigation between the dashboard and reports.

Select `1 day`, `7 days`, or `30 days` under `Date range` in `Report preview`.
The preview starts at 30 days. Changing the range updates the totals, trend, and site rows automatically.
The range stays selected when you switch reports or return from the dashboard.
Reports that include daily-count sites use UTC calendar days.

The site table opens with the highest visit counts first. Select `Visitors`, `Visits`, or `Sites` to sort the rows.
`Visitors` sorts by recorded unique visitors. `Visitors` and `Visits` start with the highest count first. `Sites` starts A–Z by site name.
Select the active heading again to reverse the order. Its arrow shows the direction.
The report keeps the sort when you change the date range, switch reports, or return from the dashboard.

The preview plots the full daily trend with Date (UTC) and count axes and a Visits/Unique legend.
Visits combines detailed page views and daily request counts. Unique sums the recorded unique visitor counts for the selected sites.
Daily-count sites contribute zero unique visitors to report totals, daily trends, and site rows because they store no visitor identifiers.
The whole-window total counts a recorded visitor once per site, including when that visitor appears on multiple dates.

Hover over the plot or tap it to show the nearest UTC date and exact counts.
Focus the graph and use the arrow keys to move between dates. Home and End select the first and last dates; Escape hides the values.

## Mobile statistics

Select the statistics icon immediately left of the account avatar to open `Statistics`.
The report shows traffic for all sites that the account can view, including team sites.
Global administrators see all sites.
Statistics remains available when the selected site has no dashboard data.

Select `30d`, `7d`, or `1d` under `All-sites traffic` to update the totals and site rows.
Statistics starts at `30d` and keeps the selected range when you return to the screen during the same sign-in session.

The `All-sites traffic` section shows Visitors, Visits, and Sites in one summary row when the cards and their formatted counts fit at the current text size. The summary stacks when a count needs more width.
Each site row shows the site name on the left and its visit and unique visitor counts on the right.
When larger text needs more room, each site row stacks its name and counts to use the full width.

Tap the `Visitors`, `Visits`, or `Sites` summary card to sort the site rows. Tap the active card again to reverse the order.
The arrow shows the active sort direction. Statistics keeps the sort after date-range changes and when you return to the screen during the same sign-in session.

Select a site row to open that site's overview. The traffic interval remains selected.
Select the Bootstrap house icon left of the avatar to open the previous site and tab.
Daily-count sites show accepted requests and do not collect visitor identifiers.
Detailed sites retain their own unique visitor counts in mixed reports.
The Visitors tile shows recorded unique visitors summed across the sites that collect visitor identifiers.
Sites with no traffic show zero. Daily-count sites contribute their request counts.
The API supplies the numeric recorded visitor total, with daily-count sites contributing zero.
Statistics displays this total and numeric per-site counts directly.
Statistics loads current data on entry and when the app returns from the background.

While open, it updates every 30 seconds and recovers automatically after request failures.
The per-site `Reports` tab contains only the selected-site email schedule.

The mobile report sends the selected `days` value and `scope=visible` to `GET /api/reports/traffic/portfolio`.
The `visible` scope uses the same access rules as `GET /api/sites`.
The default `owned` scope, custom reports, and email schedules keep their owner and creator rules.
The API rejects unknown scopes and the combination of `scope=visible` with a custom report ID.

## Traffic intervals

Web and mobile offer all traffic, 30 days, seven days, and one day.
Select `All`, `30d`, `7d`, or `1d` on the mobile Traffic tab.
Select `All`, `30 days`, `7 days`, or `1 day` on web.
The web interval also applies to traffic CSV exports.

The selected interval applies to all traffic panels and remains selected after a site change.
`7d` includes the current UTC day and the preceding six UTC days.
Aggregate sites show daily request counts. Their unique visitor, engagement, device, and location metrics remain unavailable.

## Location maps

Web and mobile use the same Natural Earth world geography and equirectangular projection.
Country shading shows all geographic page views in the selected interval, including areas outside the ranked rows.
Point bubbles group visits with the same coordinates. A point comes from trusted edge coordinates or from a city estimate in the local IP database. Mobile sizes these bubbles by unique visitors and labels the selected point. Web sizes them by page views. It labels a point only when the label fits near its bubble without overlapping another label.
Point details identify the evidence. Trusted edge points show their confidence. IP city points show `IP estimate` and no confidence. A point with both sources shows the trusted edge confidence.
The ranked rows group compatible country and region evidence.
On web, the Locations table below the map lists the ranked areas with unique visitors and page views. A pill marks the evidence of each area: `Edge`, `IP estimate`, or `Edge + IP`. The `Edge + IP` pill shows the page views of each source on hover. Browser language, browser time zone, local network, and unknown location rows appear under `Not on the map`. Without a mapped country or point, the table appears without the map. `No location data yet.` appears when the report has no rows, countries, or points.
Mobile lists the page views of each source with the row. Countries without an outline appear with their counts.
On mobile, the table ranks areas by unique visitors, then by page views. Select an area to expand its source details and highlight its highest-ranked point when available. Selecting a point that belongs to several areas expands the highest-ranked associated row in the table.
Tap the selected area again to collapse its details. Browser and network context appears below the geographic rows. Trusted points with an unresolved country have their own context row.
The mobile map fits the available width up to 720 points. Location selection remains after rotation.

Each area, country, and site total counts distinct visitor IDs independently. A visitor can appear in several areas over time. Visits without an ID add page views.

Light and dark themes apply automatically. Aggregate sites keep location metrics unavailable.
The map uses local assets and does not request external map tiles.

## Mobile traffic metrics

The overview traffic card and detailed Traffic panels use unique visitors as their primary count.
Top pages, sources, and devices use that count for values, bar lengths, and rank.
Locations use that count for bubble size and rank.

The Trend card follows Locations and shows a chronological line graph for all returned dates.
Its X axis shows `Date (UTC)`. Its Y axis shows `Unique visitors`.
Aggregate sites show the same graph under Daily counts, with `Requests` on the Y axis.

The graph includes zero counts and single-day data. Accessibility services can read the exact daily counts.

Page views appear as explicitly labeled supporting information and include repeat views.
`Returning` measures visitors with more than one page view in the selected interval.
`Pages/visitor` remains the average page count per tracked visitor.
The mobile client requests `sort=unique_visitors` for detailed breakdowns.

Web and email reports rank areas by page views. Scheduled emails use the same area grouping and source counts.

## Location map signals

Reports use the current local database for recent and historical visits with usable public IPs. The estimate reflects the visitor's connection and may describe a VPN, mobile carrier, or corporate network. [IP geolocation by DB-IP](https://db-ip.com)

Regions resolve to a verified first-level subdivision. A local IP estimate can supply the region when it agrees with the trusted edge country and the edge supplies no verified region. Where the evidence supports only a country, the visit contributes to that country's counts.
A visit without trusted edge coordinates adds an IP city point when the IP estimate agrees with the counted country and region, and with any city that the trusted edge reported. The recent-visit list and the traffic export use the same city estimate, and the export fills its city column. A city that the trusted edge reported keeps its edge source and confidence there.
Browser time zone, browser language, local network, and unknown location appear as context alongside the geographic counts. The map uses geographic evidence from the trusted edge and the local IP database.

## Mobile account settings

Open the avatar menu. Select `Settings` to see the account email, account role, and site access roles.
The avatar uses the account image, or an email initial when no image is present.
Select the close icon to open the selected site, tab, and traffic interval.

The `Sign out` action is on the settings screen.

Choose `Light`, `Dark`, or `System` under `Appearance`.
Changes apply immediately and save automatically on this app installation.
`System` follows device appearance changes, including after the app returns from the background.
The preference remains after sign-out and is restored when the app opens again.

Storage errors remain visible. Select a theme again to retry a failed write.

The account photo loads through the authenticated mobile client.
The email initial remains visible while the photo loads or cannot be shown.
Account changes cancel the previous photo request.
The photo loads again when the app returns to the foreground.

## Mobile overview navigation

Select an overview card to open its detail tab:

- `Feedback` opens `Feedback`.
- `Subscribers` opens `Subscribers`.
- `Unique visitors` for detailed sites and `Requests` for aggregate sites open `Traffic`.
- `Health` opens `Health`.
- `Sentry` opens `LA Sentry`.

The complete card is a button, including when its count is zero.
The selected site and traffic interval remain selected.
The destination tab becomes visible. Accessibility focus moves to its content heading.
