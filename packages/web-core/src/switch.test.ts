import { expect, test, vi } from "vitest";
import { makeSwitchState, sameSwitchState } from "./server/switch-state";
import { readSwitchFragment, readSwitchState, switchFragment } from "./switch-fragment";

vi.mock("@tanstack/react-start/server-only", () => ({}));

test("AB15: a state is 32 random bytes as text, new each time", () => {
    const state = makeSwitchState();
    expect(state).toMatch(/^[A-Za-z0-9_-]{43}$/);
    expect(Buffer.from(state, "base64url")).toHaveLength(32);
    expect(makeSwitchState()).not.toBe(state);
});

test("AB15: only the state of this browser matches", () => {
    const state = makeSwitchState();
    expect(sameSwitchState(state, state)).toBe(true);
    expect(sameSwitchState(state, makeSwitchState())).toBe(false);
    expect(sameSwitchState(state, state.slice(1))).toBe(false);
    expect(sameSwitchState(undefined, state)).toBe(false);
    expect(sameSwitchState(state, undefined)).toBe(false);
    expect(sameSwitchState("", "")).toBe(false);
});

test("AB15: the fragment carries key and state", () => {
    const state = makeSwitchState();
    const fragment = switchFragment("key_A-1", state);
    expect(fragment).toBe(`#key_A-1.${state}`);
    expect(readSwitchFragment(fragment)).toEqual({ key: "key_A-1", state });
    expect(readSwitchState(`#${state}`)).toBe(state);
});

test.each(["", "#", "#onlyone", "#.state", "#key.", "#a.b.c", "#key.sta te", "#key.<x>", `#${"a".repeat(101)}.b`])(
    "AB15: the wrong form %j reads as nothing",
    (hash) => {
        expect(readSwitchFragment(hash)).toBeNull();
    },
);

test.each(["", "#", "#a.b", "#a b", `#${"a".repeat(101)}`])("AB15: the wrong state %j reads as nothing", (hash) => {
    expect(readSwitchState(hash)).toBeNull();
});
