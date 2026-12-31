import { expect, test } from "vitest";
import { deviceLabel } from "./device-label";

const webkit = "AppleWebKit/537.36 (KHTML, like Gecko)";

test.each([
    [`Mozilla/5.0 (Windows NT 10.0; Win64; x64) ${webkit} Chrome/140.0 Safari/537.36`, "Chrome di Windows"],
    [`Mozilla/5.0 (Windows NT 10.0; Win64; x64) ${webkit} Chrome/140.0 Safari/537.36 Edg/140.0`, "Edge di Windows"],
    [`Mozilla/5.0 (X11; Linux x86_64) ${webkit} Chrome/140.0 Safari/537.36 OPR/120.0`, "Opera di Linux"],
    ["Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7; rv:142.0) Gecko/20100101 Firefox/142.0", "Firefox di macOS"],
    [`Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) ${webkit} Version/19.0 Safari/605.1.15`, "Safari di macOS"],
    [`Mozilla/5.0 (iPhone; CPU iPhone OS 19_0 like Mac OS X) ${webkit} CriOS/140.0 Mobile Safari`, "Chrome di iOS"],
    [`Mozilla/5.0 (iPad; CPU OS 19_0 like Mac OS X) ${webkit} Version/19.0 Safari/604.1`, "Safari di iPadOS"],
    [
        `Mozilla/5.0 (Linux; Android 15) ${webkit} SamsungBrowser/28.0 Chrome/130 Mobile Safari`,
        "Samsung Internet di Android",
    ],
    [`Mozilla/5.0 (X11; CrOS x86_64 1) ${webkit} Chrome/140.0 Safari/537.36`, "Chrome di ChromeOS"],
    ["curl/8.7.1 (Windows)", "Peramban lain di Windows"],
    ["Mozilla/5.0 Firefox/142.0", "Firefox"],
    ["", "Peramban lain"],
    [null, "Peramban lain"],
    [undefined, "Peramban lain"],
])("the label of %s is %s", (agent, label) => {
    expect(deviceLabel(agent)).toBe(label);
});

test("a very long User-Agent still gives a label of at most 200 characters", () => {
    expect(deviceLabel(`${"x".repeat(5000)} Chrome/1 Windows`).length).toBeLessThanOrEqual(200);
});
