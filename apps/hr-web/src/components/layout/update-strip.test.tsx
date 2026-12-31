import { NEW_BUILD_EVENT } from "@hris/web-core/server-fn-fetch";
import { act, render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { UpdateStrip } from "./update-strip";

test("a newer release shows a strip with Muat Ulang and never reloads by itself (FA15, DS-EMP06)", () => {
    render(<UpdateStrip />);
    expect(screen.queryByRole("button", { name: "Muat Ulang" })).toBeNull();
    act(() => void window.dispatchEvent(new Event(NEW_BUILD_EVENT)));
    screen.getByRole("button", { name: "Muat Ulang" });
    expect(screen.getByRole("status").textContent).toContain("Versi baru tersedia.");
});
