// The one file that reaches MapLibre (FA16): the component imports it only when a map is drawn. The tiles come from the
// map service straight to the browser, the second exception to FA02 beside the storage (ADR 0029).
import {
    Map as MapLibreMap,
    Marker,
    NavigationControl,
    setWorkerUrl,
    type GeoJSONSource,
    type LngLat,
} from "maplibre-gl";
import "maplibre-gl/dist/maplibre-gl.css";
// A file of this app, so `worker-src 'self'` allows it. Without this, MapLibre looks for it beside its own chunk.
import workerUrl from "maplibre-gl/dist/maplibre-gl-worker.mjs?url";
import { circleRing, isOnEarth, type MapPoint, sixDecimals } from "./geometry";
import { MAP_NAMES } from "./map.labels";

export type MapView = { point: MapPoint | null; radius: number | null; readOnly: boolean };
type Options = {
    styleUrl: string;
    view: MapView;
    onPoint: (point: MapPoint) => void;
    onReady: () => void;
    /** The map cannot show. A lost tile is no reason. */
    onError: () => void;
};

const INDONESIA = { center: [118, -2.5] as [number, number], zoom: 4 };
const STREET_ZOOM = 16;
const AREA = "radius";

const usable = (point: MapPoint | null) => (point && isOnEarth(point) ? point : null);
const same = (a: MapPoint, b: MapPoint | null) => a.latitude === b?.latitude && a.longitude === b.longitude;

function area({ point, radius }: MapView) {
    const center = usable(point);
    const ring = center && radius !== null && radius > 0 ? circleRing(center, radius) : null;
    return {
        type: "FeatureCollection" as const,
        features: ring
            ? [
                  {
                      type: "Feature" as const,
                      properties: {},
                      geometry: { type: "Polygon" as const, coordinates: [ring] },
                  },
              ]
            : [],
    };
}

/**
 * MapLibre asks here before each request. Only the origin of the style passes: the policy of the worker stops the other
 * hosts too, but not an address on this app, which would get the session cookie (ADR 0029). `blob:` and `data:` reach no
 * host. MapLibre catches the error: a refused tile is a lost tile, and another refused file is its `error` event.
 */
function onlyFrom(styleUrl: string) {
    const { origin } = new URL(styleUrl);
    return (url: string) => {
        if (!/^(blob|data):/.test(url) && new URL(url, location.href).origin !== origin) {
            throw new Error("The map refused an address of another origin.");
        }
        // The worker has no referrer policy of the page, so each request says it itself.
        return { url, referrerPolicy: "no-referrer" as const };
    };
}

/** Throws when the browser cannot draw a map. */
export function createLocationMap(container: HTMLElement, { styleUrl, view, onPoint, onReady, onError }: Options) {
    setWorkerUrl(workerUrl);
    // The paint of MapLibre takes no CSS variable, so the token of `:root` is read here (FU02).
    const color = getComputedStyle(document.documentElement).getPropertyValue("--primary").trim();
    const first = usable(view.point);
    const map = new MapLibreMap({
        container,
        style: styleUrl,
        ...(first ? { center: [first.longitude, first.latitude], zoom: STREET_ZOOM } : INDONESIA),
        attributionControl: { compact: false },
        dragRotate: false,
        touchPitch: false,
        locale: MAP_NAMES,
        transformRequest: onlyFrom(styleUrl),
    });
    map.addControl(new NavigationControl({ showCompass: false }));
    const pin = new Marker({ color, draggable: !view.readOnly });
    pin.getElement().classList.add("rounded-md", "focus-visible:ring-2", "focus-visible:ring-ring");

    let shown = view;
    let known = first; // the point that the view already shows
    let placed = false;
    let loaded = false;
    let removed = false;

    function draw() {
        const point = usable(shown.point);
        pin.setDraggable(!shown.readOnly);
        if (point) {
            pin.setLngLat([point.longitude, point.latitude]);
            // `addTo` takes the element out and puts it back, and a focused pin would lose the arrow keys.
            if (!placed) pin.addTo(map);
        } else if (placed) pin.remove();
        placed = point !== null;
        if (loaded) map.getSource<GeoJSONSource>(AREA)?.setData(area(shown));
    }

    function choose(at: LngLat) {
        const { lng, lat } = at.wrap();
        known = { latitude: sixDecimals(lat), longitude: sixDecimals(lng) };
        onPoint(known);
    }

    map.on("click", ({ lngLat, originalEvent }) => {
        const onPin = originalEvent.target instanceof Node && pin.getElement().contains(originalEvent.target);
        if (!shown.readOnly && !onPin) choose(lngLat);
    });
    pin.on("dragend", () => choose(pin.getLngLat()));
    map.on("load", () => {
        loaded = true;
        map.addSource(AREA, { type: "geojson", data: area(shown) });
        map.addLayer({
            id: "radius-fill",
            type: "fill",
            source: AREA,
            paint: { "fill-color": color, "fill-opacity": 0.2 },
        });
        map.addLayer({
            id: "radius-line",
            type: "line",
            source: AREA,
            paint: { "line-color": color, "line-width": 2 },
        });
        onReady();
    });
    map.on("error", (event) => {
        if (!loaded && !("tile" in event)) onError();
    });
    draw();

    return {
        /** Shows new values of the form. A point from outside moves the view; the own click or drag does not. */
        update(next: MapView) {
            if (removed) return;
            shown = next;
            const point = usable(next.point);
            if (point && !same(point, known)) {
                map.jumpTo({
                    center: [point.longitude, point.latitude],
                    zoom: Math.max(map.getZoom(), STREET_ZOOM),
                });
                known = point;
            }
            draw();
        },
        remove() {
            removed = true;
            pin.remove();
            map.remove();
        },
    };
}
