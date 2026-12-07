import type { LocationCountryTotal, LocationPoint } from "./types";
import type { ThemeColors } from "./theme";
import { locationCountryPaths, locationWorldLandPath, locationMapWidth, locationMapHeight, projectLocationCoordinates } from "./location-world";

type LocationMapMarker = { location: LocationPoint; x: number; y: number; radius: number };

function escapeXML(value: string): string {
  return value.replace(/[&<>"']/g, character => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&apos;" })[character]!);
}

// Expo Image's Android data URL loader requires base64 bytes.
function base64UTF8(value: string): string {
  const bytes = encodeURIComponent(value).replace(/%([0-9A-F]{2})/g, (_, hex: string) => String.fromCharCode(parseInt(hex, 16)));
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
  let result = "";
  for (let index = 0; index < bytes.length; index += 3) {
    const group = (bytes.charCodeAt(index) << 16) | (bytes.charCodeAt(index + 1) << 8) | bytes.charCodeAt(index + 2);
    result += alphabet[(group >>> 18) & 63] + alphabet[(group >>> 12) & 63];
    result += index + 1 < bytes.length ? alphabet[(group >>> 6) & 63] : "=";
    result += index + 2 < bytes.length ? alphabet[group & 63] : "=";
  }
  return result;
}

export function locationMapMarkers(points: LocationPoint[]): LocationMapMarker[] {
  const maximum = Math.max(1, ...points.map(point => point.unique_visitor_count));
  return points.map(location => {
    const { x, y } = projectLocationCoordinates(location);
    const radius = 5 + Math.sqrt(location.unique_visitor_count / maximum) * 17;
    return {
      location,
      x: Math.max(radius + 16, Math.min(locationMapWidth - radius - 16, x)),
      y: Math.max(radius + 16, Math.min(locationMapHeight - radius - 16, y)),
      radius,
    };
  });
}

export function locationMapImage(countries: LocationCountryTotal[], markers: LocationMapMarker[], colors: ThemeColors, labelWidth: number, selected?: LocationMapMarker): string | null {
  const maximumCountryViews = Math.max(1, ...countries.map(country => country.visit_count));
  const countryPaths = countries.map(country => {
    const geography = locationCountryPaths.get(country.country);
    if (!geography) return "";
    const opacity = (0.28 + 0.62 * Math.sqrt(country.visit_count / maximumCountryViews)).toFixed(2);
    return `<path class="traffic-map__country" data-location-country="${country.country}" data-visit-count="${country.visit_count}" data-unique-visitor-count="${country.unique_visitor_count}" d="${geography.outline}" fill="${colors.teal}" fill-opacity="${opacity}">
      <title>${escapeXML(country.label)}: ${country.unique_visitor_count} unique visitors, ${country.visit_count} page views</title>
    </path>`;
  }).join("");
  if (markers.length === 0 && countryPaths === "") return null;
  const grid = [-120, -60, 0, 60, 120].map(longitude => {
    const { x } = projectLocationCoordinates({ latitude: 0, longitude });
    return `<line x1="${x}" y1="0" x2="${x}" y2="${locationMapHeight}"/>`;
  }).concat([-45, 0, 45].map(latitude => {
    const { y } = projectLocationCoordinates({ latitude, longitude: 0 });
    return `<line x1="0" y1="${y}" x2="${locationMapWidth}" y2="${y}"/>`;
  })).join("");
  const bubble = (marker: LocationMapMarker) => {
    const { location, x, y, radius } = marker;
    const active = marker === selected;
    return `<g><title>${escapeXML(location.label)}: ${location.unique_visitor_count} unique visitors, ${location.visit_count} page views</title>
      <circle class="traffic-map__bubble" cx="${x.toFixed(2)}" cy="${y.toFixed(2)}" r="${radius.toFixed(2)}" fill="${colors.teal}" fill-opacity="${active ? 0.65 : 0.35}" stroke="${active ? colors.ink : colors.tealDark}" stroke-width="${active ? 2.5 : 1.5}"/>
    </g>`;
  };
  const bubbles = markers.filter(marker => marker !== selected).map(bubble).join("");
  const activeMarker = selected ? bubble(selected) + locationMapLabel(selected, colors, labelWidth) : "";
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${locationMapWidth}" height="${locationMapHeight}" viewBox="0 0 ${locationMapWidth} ${locationMapHeight}" data-map-source="natural-earth-110m" data-projection="equirectangular">
    <rect width="${locationMapWidth}" height="${locationMapHeight}" fill="${colors.surface}"/>
    <path class="traffic-map__land" d="${locationWorldLandPath}" fill="${colors.surfaceAlt}" stroke="${colors.muted}" stroke-opacity="0.5" stroke-width="0.75"/>
    ${countryPaths}<g stroke="${colors.border}" stroke-width="1">${grid}</g>${bubbles}${activeMarker}
  </svg>`;
  return `data:image/svg+xml;base64,${base64UTF8(svg)}`;
}

function locationMapLabel({ location, x, y, radius }: LocationMapMarker, colors: ThemeColors, canvasWidth: number): string {
  const characters = Array.from(location.label);
  const label = characters.length > 16 ? `${characters.slice(0, 15).join("")}…` : location.label;
  const scale = locationMapWidth / canvasWidth;
  const width = Math.min(locationMapWidth - 16, Math.max(58, Math.min(130, characters.length * 6.5 + 18)) * scale);
  const height = 20 * scale;
  const left = Math.max(8, Math.min(locationMapWidth - width - 8, x - width / 2));
  const below = y <= locationMapHeight / 2;
  const top = below ? y + radius + 6 : y - radius - 6 - height;
  return `<line x1="${x}" y1="${below ? y + radius : y - radius}" x2="${left + width / 2}" y2="${below ? top : top + height}" stroke="${colors.muted}"/>
    <rect x="${left}" y="${top}" width="${width}" height="${height}" rx="${4 * scale}" fill="${colors.surface}" stroke="${colors.border}"/>
    <text class="traffic-map__bubble-label" x="${left + width / 2}" y="${top + height / 2}" text-anchor="middle" dominant-baseline="central" fill="${colors.ink}" font-size="${11 * scale}" font-family="sans-serif">${escapeXML(label)}</text>`;
}
