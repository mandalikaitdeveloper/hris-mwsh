// The meter of a new password (BR16, BR43). It helps the person while they type; the API decides.

export type PasswordRules = { length: boolean; letters: boolean; digit: boolean; symbol: boolean; simple: boolean };
export type PasswordStrength = { level: 0 | 1 | 2 | 3 | 4; rules: PasswordRules };

/** Lengths of BR16. The page does not know the second factor, so both count. */
const SHORTEST_WITH_FACTOR = 8;
const SHORTEST = 15;

const KEYBOARD_ROWS = ["1234567890", "qwertyuiop", "asdfghjkl", "zxcvbnm"];
const KEYBOARD_RUNS = KEYBOARD_ROWS.flatMap((row) => [row, [...row].reverse().join("")]).flatMap((row) =>
    Array.from({ length: row.length - 4 }, (_, start) => row.slice(start, start + 5)),
);

/** 4 equal characters, or 4 letters or digits that count up or down. */
function hasRun(characters: string[]) {
    return characters.some((_, start) => {
        const part = characters.slice(start, start + 4);
        if (part.length < 4) return false;
        if (part.every((character) => character === part[0])) return true;
        if (!/^(?:[a-z]{4}|[0-9]{4})$/.test(part.join(""))) return false;
        const codes = part.map((character) => character.charCodeAt(0));
        const steps = codes.slice(1).map((code, i) => code - Number(codes[i]));
        return steps.every((step) => step === 1) || steps.every((step) => step === -1);
    });
}

export function passwordStrength(password: string): PasswordStrength {
    const text = password.normalize("NFC");
    const characters = [...text]; // code points, as the API counts
    const small = text.toLowerCase();
    const rules: PasswordRules = {
        length: characters.length >= SHORTEST,
        letters: /\p{Ll}/u.test(text) && /\p{Lu}/u.test(text),
        digit: /\p{Nd}/u.test(text),
        symbol: /[^\p{L}\p{Nd}]/u.test(text),
        simple: text !== "" && !hasRun([...small]) && !KEYBOARD_RUNS.some((run) => small.includes(run)),
    };
    return { level: levelOf(characters, rules), rules };
}

function levelOf(characters: string[], rules: PasswordRules): PasswordStrength["level"] {
    if (characters.length === 0) return 0;
    const met = rules.letters && rules.digit && rules.symbol && rules.simple;
    if (!met || characters.length < SHORTEST_WITH_FACTOR) return 1;
    if (!rules.length) return 2;
    return characters.length >= 20 && new Set(characters).size >= 10 ? 4 : 3;
}
