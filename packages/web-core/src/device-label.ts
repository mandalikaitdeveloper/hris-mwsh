/** The name of a trusted device in the list of the person: "<browser> di <system>", from a User-Agent. */
// Order matters: most browsers also name the ones that they come from.
const BROWSERS: [RegExp, string][] = [
    [/Edg(?:e|A|iOS)?\//, "Edge"],
    [/OPR\/|OPiOS\//, "Opera"],
    [/SamsungBrowser\//, "Samsung Internet"],
    [/Firefox\/|FxiOS\//, "Firefox"],
    [/Chrome\/|CriOS\//, "Chrome"],
    [/Version\/.*Safari\//, "Safari"],
];
const SYSTEMS: [RegExp, string][] = [
    [/Windows/, "Windows"],
    [/Android/, "Android"],
    [/iPhone|iPod/, "iOS"],
    [/iPad/, "iPadOS"],
    [/CrOS/, "ChromeOS"],
    [/Mac OS X|Macintosh/, "macOS"],
    [/Linux/, "Linux"],
];

const match = (rules: [RegExp, string][], agent: string) => rules.find(([pattern]) => pattern.test(agent))?.[1];

/** Never empty, and far below the 200 characters of the API: every part comes from the lists above. */
export function deviceLabel(userAgent: string | null | undefined): string {
    const agent = userAgent ?? "";
    const browser = match(BROWSERS, agent) ?? "Peramban lain";
    const system = match(SYSTEMS, agent);
    return system ? `${browser} di ${system}` : browser;
}
