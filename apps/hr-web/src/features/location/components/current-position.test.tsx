// The position of the device. The browser service is the fake; no test reads a real position.
import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { CurrentPosition } from "./current-position";

type Success = (position: { coords: { latitude: number; longitude: number; accuracy: number } }) => void;
type Failure = (error: { code: number }) => void;
const getCurrentPosition = vi.fn<(success: Success, failure: Failure, options: PositionOptions) => void>();
const watchPosition = vi.fn();
const onPoint = vi.fn();
const EMPTY = ",";
const AT = "-6.175392,106.827153";
const OTHER = "-6.200000,106.800000";

const service = (value: unknown) => Object.defineProperty(navigator, "geolocation", { value, configurable: true });
const before = Object.getOwnPropertyDescriptor(navigator, "geolocation");
beforeEach(() => {
    vi.resetAllMocks();
    service({ getCurrentPosition, watchPosition });
});
afterEach(() => {
    if (before) Object.defineProperty(navigator, "geolocation", before);
    else Reflect.deleteProperty(navigator, "geolocation");
});

function show(pointKey = EMPTY) {
    const element = (key: string, saving = false) => (
        <CurrentPosition pointKey={key} saving={saving} onPoint={onPoint} />
    );
    const view = render(element(pointKey));
    return {
        ...view,
        user: userEvent.setup(),
        update: (key: string, saving?: boolean) => view.rerender(element(key, saving)),
    };
}
const button = (name = "Lokasi Saat Ini") => screen.getByRole<HTMLButtonElement>("button", { name });
const note = () => screen.getByRole("status").textContent;
const answer = (accuracy = 35, call = 0) =>
    act(() =>
        getCurrentPosition.mock.calls[call]?.[0]({
            coords: { latitude: -6.1753924, longitude: 106.8271528, accuracy },
        }),
    );
const refuse = (code: number) => act(() => getCurrentPosition.mock.calls[0]?.[1]({ code }));
const FOUND = "Titik diambil dari perangkat ini, akurasi sekitar 35 meter. Geser pin jika kurang tepat.";
const REFUSED = "Browser tidak memberi izin lokasi. Buka izin lokasi di browser, atau cari tempatnya di peta.";
const MISSING = "Lokasi perangkat tidak terdeteksi. Coba lagi, atau cari tempatnya di peta.";

test("AC29: nothing asks for a position before the press, and the press asks once, never with a watch", async () => {
    const { user } = show();
    expect(getCurrentPosition).not.toHaveBeenCalled();
    await user.click(button());
    expect(getCurrentPosition).toHaveBeenCalledExactlyOnceWith(expect.any(Function), expect.any(Function), {
        enableHighAccuracy: true,
        timeout: 10_000,
        maximumAge: 0,
    });
    expect(watchPosition).not.toHaveBeenCalled();
});

test("the position sets the point, and the accuracy shows", async () => {
    const { user, update } = show();
    await user.click(button());
    expect(button("Mencari lokasi...")).toBeTruthy();
    answer(35);
    expect(onPoint).toHaveBeenCalledExactlyOnceWith({ latitude: -6.1753924, longitude: 106.8271528 });
    update(AT); // the form wrote 6 decimals
    expect(note()).toBe(FOUND);
    button();
    update(OTHER); // the person moved the pin
    expect(note()).toBe("");
});

test.each([
    [200, "Titik diambil dari perangkat ini, akurasi sekitar 200 meter. Geser pin jika kurang tepat."],
    [1200.4, "Akurasi hanya sekitar 1.200 meter. Geser pin ke posisi yang benar."],
])("an accuracy of %s meters", async (accuracy, text) => {
    const { user, update } = show();
    await user.click(button());
    answer(accuracy);
    update(AT);
    expect(note()).toBe(text);
});

test.each([
    ["no permission", 1, REFUSED],
    ["no position", 2, MISSING],
    ["a time limit", 3, MISSING],
])("AC30: %s has its text, and the button works again", async (_, code, text) => {
    const { user } = show();
    await user.click(button());
    refuse(code);
    expect(note()).toBe(text);
    expect(button().disabled).toBe(false);
    expect(onPoint).not.toHaveBeenCalled();
});

test("AC30: a browser without the service says that no position was found", async () => {
    service(undefined);
    const { user } = show();
    await user.click(button());
    expect(note()).toBe(MISSING);
});

describe("an answer that comes too late changes nothing", () => {
    test("after a second press: only the newer answer counts", async () => {
        const { user } = show();
        await user.click(button());
        await user.click(button("Mencari lokasi..."));
        answer(35, 0);
        expect(onPoint).not.toHaveBeenCalled();
        answer(35, 1);
        expect(onPoint).toHaveBeenCalledOnce();
    });

    test("after the page closed", async () => {
        const { user, unmount } = show();
        await user.click(button());
        unmount();
        answer();
        expect(onPoint).not.toHaveBeenCalled();
    });

    test("after another change of the point", async () => {
        const { user, update } = show();
        await user.click(button());
        update(OTHER);
        button(); // the search is over
        answer();
        refuse(1);
        expect(onPoint).not.toHaveBeenCalled();
        expect(note()).toBe("");
    });

    test("during a save", async () => {
        const { user, update } = show();
        await user.click(button());
        update(EMPTY, true);
        expect(button().disabled).toBe(true);
        answer();
        expect(onPoint).not.toHaveBeenCalled();
    });
});
