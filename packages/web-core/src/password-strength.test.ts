import { expect, test } from "vitest";
import { passwordStrength } from "./password-strength";

const level = (password: string) => passwordStrength(password).level;
const rules = (password: string) => passwordStrength(password).rules;

test("an empty password has no level and meets no rule", () => {
    expect(passwordStrength("")).toEqual({
        level: 0,
        rules: { length: false, letters: false, digit: false, symbol: false, simple: false },
    });
});

test("letters need a small and a capital letter, the digit and the symbol a character of their own", () => {
    expect(rules("abc").letters).toBe(false);
    expect(rules("ABC").letters).toBe(false);
    expect(rules("aB").letters).toBe(true);
    expect(rules("éÉ").letters).toBe(true);
    expect(rules("a").digit).toBe(false);
    expect(rules("7").digit).toBe(true);
    expect(rules("aB7é").symbol).toBe(false);
    expect(rules("a b").symbol).toBe(true);
    expect(rules("a-b").symbol).toBe(true);
});

test("characters are code points of the NFC form", () => {
    expect(rules("😀".repeat(7) + "😁".repeat(7)).length).toBe(false);
    expect(rules("a".repeat(15)).length).toBe(true);
    // 14 characters once "e" and its accent are one.
    expect(rules(`Kopi-7 susu-9${"é".normalize("NFD")}`).length).toBe(false);
    expect(rules("é".normalize("NFD")).symbol).toBe(false);
});

test.each([
    "1111",
    "aaaa",
    "aAaA",
    "----",
    "1234",
    "4321",
    "abcd",
    "DcBa",
    "qwert",
    "TREWQ",
    "asdfg",
    "zxcvb",
    "mnbvc",
    "67890",
])("%s is easy to guess", (part) => {
    expect(rules(`Kp ${part} Zu`).simple).toBe(false);
});

test.each(["111", "123", "cba", "qwer", "1357", "a1b2", "yz{|", "89:;"])("%s is not", (part) => {
    expect(rules(`Kp ${part} Zu`).simple).toBe(true);
});

test.each([
    ["Ab1-xy", 1], // fewer than 8
    ["Ab1-xyz", 1],
    ["Ab1-xyzk", 2],
    ["Ab1-kopi susu", 2],
    ["Kopi-7 susu!ne", 2], // 14
    ["Kopi-7 susu!nek", 3], // 15
    ["Kopi-7 susu!nek pag", 3], // 19
    ["Kopi-7 susu!nek pagi", 4], // 20
    ["Ab1-Ab1-Ab1-Ab1-Ab1-", 3], // 20, but 4 different characters
    ["kopi-7 susu!nek pagi", 1], // no capital letter
    ["Kopi-x susu!nek pagi", 1], // no digit
    ["Kopi7xsusuxnekxpagix", 1], // no symbol
    ["Kopi-7 susu!1234 pagi", 1], // counts up
])("the level of %s is %i", (password, expected) => {
    expect(level(password)).toBe(expected);
});
