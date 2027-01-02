// The map component alone. MapLibre is a fake at its module border; the server function is a fake too.
import { AppError } from "@hris/web-core/app-error";
import { createQueryClient } from "@hris/web-core/query-client";
import { QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import * as functions from "../map.functions";
import { LocationMap } from "./location-map";

const fake = vi.hoisted(() => {
    type Listener = (event: object) => void;
    class Emitter {
        listeners: Record<string, Listener[]> = {};
        on(name: string, listener: Listener) {
            (this.listeners[name] ??= []).push(listener);
            return this;
        }
        emit(name: string, event: object = {}) {
            for (const listener of this.listeners[name] ?? []) listener(event);
        }
    }
    class FakeMap extends Emitter {
        sources: Record<string, { data: unknown; setData: (data: unknown) => void }> = {};
        layers: { id: string; paint: Record<string, unknown> }[] = [];
        jumps: { center: [number, number]; zoom: number }[] = [];
        removed = false;
        constructor(public options: Record<string, unknown> & { container: HTMLElement }) {
            super();
            if (state.broken) throw new Error("no WebGL");
            state.maps.push(this);
        }
        addControl() {}
        addSource(id: string, { data }: { data: unknown }) {
            const source = { data, setData: (next: unknown) => void (source.data = next) };
            this.sources[id] = source;
        }
        addLayer(layer: { id: string; paint: Record<string, unknown> }) {
            this.layers.push(layer);
        }
        getSource(id: string) {
            return this.sources[id];
        }
        getZoom() {
            return 4;
        }
        jumpTo(camera: { center: [number, number]; zoom: number }) {
            this.jumps.push(camera);
        }
        remove() {
            this.removed = true;
        }
    }
    class FakeMarker extends Emitter {
        element = document.createElement("div");
        at: [number, number] | undefined;
        added = 0;
        shown = false;
        draggable: boolean;
        constructor(public options: { color: string; draggable: boolean }) {
            super();
            this.draggable = options.draggable;
            state.markers.push(this);
        }
        getElement() {
            return this.element;
        }
        setLngLat(at: [number, number]) {
            this.at = at;
            return this;
        }
        getLngLat() {
            return lngLat(this.at?.[0] ?? 0, this.at?.[1] ?? 0);
        }
        addTo(map: FakeMap) {
            this.added += 1;
            this.shown = true;
            map.options.container.append(this.element);
            return this;
        }
        setDraggable(draggable: boolean) {
            this.draggable = draggable;
            return this;
        }
        remove() {
            this.shown = false;
            this.element.remove();
            return this;
        }
    }
    const lngLat = (lng: number, lat: number) => ({ lng, lat, wrap: () => lngLat(lng, lat) });
    const state = { maps: [] as FakeMap[], markers: [] as FakeMarker[], broken: false, workerUrl: "" };
    return { state, lngLat, FakeMap, FakeMarker };
});

vi.mock("maplibre-gl", () => ({
    Map: fake.FakeMap,
    Marker: fake.FakeMarker,
    NavigationControl: vi.fn(),
    setWorkerUrl: (url: string) => void (fake.state.workerUrl = url),
}));
vi.mock("../map.functions");
const server = vi.mocked(functions);

const STYLE = "https://tiles.example.test/styles/liberty";
const DOWN = "Peta tidak dapat dimuat. Koordinat tetap dapat diisi.";
const MONAS = { latitude: -6.175392, longitude: 106.827153 };
const EMPTY = { type: "FeatureCollection", features: [] };

beforeEach(() => {
    vi.resetAllMocks();
    Object.assign(fake.state, { maps: [], markers: [], broken: false });
    server.mapStyleFn.mockResolvedValue({ styleUrl: STYLE });
    const tokens = document.createElement("style");
    tokens.textContent = ":root { --primary: rgb(1, 2, 3); }";
    document.head.replaceChildren(tokens);
});
afterEach(() => document.head.replaceChildren());

type Props = Parameters<typeof LocationMap>[0];
function show(props: Partial<Props> = {}, onSessionEnd = () => {}) {
    const client = createQueryClient(onSessionEnd);
    const onPointChange = vi.fn<Props["onPointChange"]>();
    const element = (next: Partial<Props>) => (
        <QueryClientProvider client={client}>
            <LocationMap point={null} radius={null} onPointChange={onPointChange} {...props} {...next} />
        </QueryClientProvider>
    );
    const view = render(element({}));
    return { ...view, onPointChange, update: (next: Partial<Props>) => view.rerender(element(next)) };
}

/** The map and its pin, after the dynamic import. */
async function built() {
    await waitFor(() => expect(fake.state.maps.length).toBeGreaterThan(0));
    const map = fake.state.maps.at(-1);
    const marker = fake.state.markers.at(-1);
    if (!map || !marker) throw new Error("no map");
    return { map, marker };
}
async function loaded() {
    const both = await built();
    act(() => both.map.emit("load"));
    return both;
}
const click = (map: InstanceType<typeof fake.FakeMap>, lng: number, lat: number, target?: EventTarget) =>
    act(() => map.emit("click", { lngLat: fake.lngLat(lng, lat), originalEvent: { target: target ?? null } }));
const ring = (map: InstanceType<typeof fake.FakeMap>) => map.sources.radius?.data;

test("AC14: without the setting the map says that it is down, and nothing throws", async () => {
    server.mapStyleFn.mockResolvedValue({ styleUrl: null });
    show();
    expect((await screen.findByRole("alert")).textContent).toContain(DOWN);
    screen.getByRole("button", { name: "Coba Lagi" });
    screen.getByText("© OpenStreetMap");
    expect(fake.state.maps).toEqual([]);
});

test("a setting that cannot be read is the same state", async () => {
    server.mapStyleFn.mockRejectedValue(new Error("lost"));
    show();
    await waitFor(() => expect(screen.getByRole("alert").textContent).toContain(DOWN), { timeout: 5000 });
});

test("a session that ended takes the way of every other read (BR25)", async () => {
    server.mapStyleFn.mockRejectedValue(
        new AppError({ status: 401, code: "unauthenticated", message: "x", details: [], requestId: "request-1" }),
    );
    const ended = vi.fn();
    show({}, ended);
    await waitFor(() => expect(ended).toHaveBeenCalledOnce());
});

test("the map takes the style, the worker of the own origin, and sends no referrer (ADR 0029)", async () => {
    show();
    const { map } = await loaded();
    expect(map.options.style).toBe(STYLE);
    expect(fake.state.workerUrl).toMatch(/^\/(?!\/).*maplibre-gl-worker.*\.mjs/);
    const transform = map.options.transformRequest as (url: string) => object;
    expect(transform("https://tiles.example.test/planet")).toEqual({
        url: "https://tiles.example.test/planet",
        referrerPolicy: "no-referrer",
    });
    screen.getByText("© OpenStreetMap"); // AC15
    expect(screen.queryByRole("alert")).toBeNull();
});

const transformOf = async () => {
    show();
    const { map } = await built();
    return map.options.transformRequest as (url: string) => { url: string };
};

test.each([
    "https://evil.test/vector/1/2/3.pbf",
    "http://tiles.example.test/planet", // another scheme
    "https://tiles.example.test:8443/planet", // another port
    "https://tiles.example.test.evil.test/planet",
    "/assets/tile.pbf", // resolves to the app, which is not the style host
])("a request to another origin than the style is refused: %s (FS08, ADR 0029)", async (url) => {
    const transform = await transformOf();
    expect(() => transform(url)).toThrow();
});

test.each(["blob:http://localhost:3000/5f0c", "data:image/png;base64,AAAA"])(
    "an address of MapLibre itself, which reaches no host, passes: %s",
    async (url) => {
        const transform = await transformOf();
        expect(transform(url).url).toBe(url);
    },
);

test("a click sets the point with 6 decimals", async () => {
    const { onPointChange } = show();
    const { map } = await loaded();
    click(map, 106.82715349, -6.17539249);
    expect(onPointChange).toHaveBeenCalledExactlyOnceWith(MONAS);
});

test("a drag or an arrow key of the pin sets the point with 6 decimals", async () => {
    const { onPointChange } = show({ point: MONAS });
    const { marker } = await loaded();
    expect(marker.draggable).toBe(true); // MapLibre moves a draggable default pin with the arrow keys
    act(() => {
        marker.setLngLat([106.90000049, -6.20000051]);
        marker.emit("dragend");
    });
    expect(onPointChange).toHaveBeenCalledExactlyOnceWith({ latitude: -6.200001, longitude: 106.9 });
});

test("a click on the pin itself keeps the point", async () => {
    const { onPointChange } = show({ point: MONAS });
    const { map, marker } = await loaded();
    click(map, 106.8, -6.1, marker.element);
    expect(onPointChange).not.toHaveBeenCalled();
});

test("read-only: the pin cannot move and a click sets nothing; the change of the prop applies at once", async () => {
    const { onPointChange, update } = show({ point: MONAS, readOnly: true });
    const { map, marker } = await loaded();
    expect(marker.draggable).toBe(false);
    click(map, 106.8, -6.1);
    expect(onPointChange).not.toHaveBeenCalled();
    update({ point: MONAS, readOnly: false });
    expect(marker.draggable).toBe(true);
    click(map, 106.8, -6.1);
    expect(onPointChange).toHaveBeenCalledOnce();
});

test("the pin stands at the point, is added once so that it keeps the focus, and goes away with the point", async () => {
    const { update } = show({ point: MONAS });
    const { map, marker } = await loaded();
    expect(marker.at).toEqual([MONAS.longitude, MONAS.latitude]);
    expect(map.options.center).toEqual([MONAS.longitude, MONAS.latitude]);
    update({ point: { latitude: -6.2, longitude: 106.9 } });
    expect(marker.at).toEqual([106.9, -6.2]);
    expect(marker.added).toBe(1);
    update({ point: null });
    expect(marker.shown).toBe(false);
});

test("a point from outside moves the view; the own click and drag do not", async () => {
    const { update } = show();
    const { map } = await loaded();
    click(map, 106.9, -6.2);
    update({ point: { latitude: -6.2, longitude: 106.9 } });
    expect(map.jumps).toEqual([]);
    update({ point: MONAS }); // typed coordinates, or a result of the search
    expect(map.jumps).toEqual([{ center: [MONAS.longitude, MONAS.latitude], zoom: 16 }]);
});

test("the circle follows the point and the radius, also when they come before the map loaded", async () => {
    const { update } = show({ point: MONAS, radius: 100 });
    const { map } = await built();
    update({ point: MONAS, radius: 200 });
    act(() => map.emit("load"));
    const { circleRing } = await import("../geometry");
    const polygon = (radius: number) => ({
        type: "FeatureCollection",
        features: [
            {
                type: "Feature",
                properties: {},
                geometry: { type: "Polygon", coordinates: [circleRing(MONAS, radius)] },
            },
        ],
    });
    expect(ring(map)).toEqual(polygon(200));
    update({ point: MONAS, radius: 300 });
    expect(ring(map)).toEqual(polygon(300));
    update({ point: MONAS, radius: Number.NaN }); // an empty number field
    expect(ring(map)).toEqual(EMPTY);
});

test("a half-typed coordinate draws nothing and does not throw", async () => {
    const { update } = show({ point: MONAS, radius: 100 });
    const { map, marker } = await loaded();
    update({ point: { latitude: 600, longitude: 106 }, radius: 100 });
    expect(marker.shown).toBe(false);
    expect(ring(map)).toEqual(EMPTY);
});

test("the pin and the circle take the color of the semantic token (FU02)", async () => {
    show({ point: MONAS, radius: 100 });
    const { map, marker } = await loaded();
    expect(marker.options.color).toBe("rgb(1, 2, 3)");
    expect(map.layers.map((layer) => Object.values(layer.paint)[0])).toEqual(["rgb(1, 2, 3)", "rgb(1, 2, 3)"]);
});

test("an error before the load is the error state; Coba Lagi builds a new map", async () => {
    show();
    const { map } = await built();
    act(() => map.emit("error", { error: new Error("no style") }));
    expect((await screen.findByRole("alert")).textContent).toContain(DOWN);
    expect(map.removed).toBe(true);
    await userEvent.click(screen.getByRole("button", { name: "Coba Lagi" }));
    await waitFor(() => expect(fake.state.maps).toHaveLength(2));
    expect(screen.queryByRole("alert")).toBeNull();
});

test("one lost tile, or any error after the load, keeps the map", async () => {
    show();
    const { map } = await built();
    act(() => map.emit("error", { error: new Error("tile"), tile: {} }));
    act(() => map.emit("load"));
    act(() => map.emit("error", { error: new Error("later") }));
    expect(screen.queryByRole("alert")).toBeNull();
    expect(map.removed).toBe(false);
});

test("a browser that cannot draw the map gets the error state", async () => {
    fake.state.broken = true;
    show();
    expect((await screen.findByRole("alert")).textContent).toContain(DOWN);
});

test("the map is freed when the component goes away", async () => {
    const { unmount } = show({ point: MONAS });
    const { map, marker } = await loaded();
    unmount();
    expect(map.removed).toBe(true);
    expect(marker.shown).toBe(false);
});
