// WCAG 2.2 contrast of the tokens of a stylesheet, shared by the tests of the tokens and of an app that restyles them.

export type Rgb = number[];

/** The hex tokens of a stylesheet, by name. */
export const tokensOf = (css: string) =>
    new Map(
        [...css.matchAll(/^\s*--([a-z-]+):\s*(#[0-9a-f]{6});/gim)].map(([, name = "", value = ""]) => [name, value]),
    );

/** The color of a token. A token may take the value of another one: `--band: var(--accent-foreground);`. */
export const colorOf = (css: string, name: string): Rgb => {
    const alias = new RegExp(`--${name}: var\\(--([a-z-]+)\\);`).exec(css)?.[1];
    const hex = tokensOf(css).get(alias ?? name);
    if (!hex) throw new Error(`styles.css has no token --${name}`);
    return [1, 3, 5].map((at) => parseInt(hex.slice(at, at + 2), 16));
};

/** A color with an opacity, as the eye sees it on a surface. */
export const over = (color: Rgb, share: number, surface: Rgb): Rgb =>
    color.map((channel, i) => channel * share + (surface[i] ?? 0) * (1 - share));

const luminance = (color: Rgb) => {
    const [r = 0, g = 0, b = 0] = color.map((channel) => {
        const share = channel / 255;
        return share <= 0.04045 ? share / 12.92 : ((share + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};

export const contrast = (first: Rgb, second: Rgb) => {
    const [low = 0, high = 0] = [luminance(first), luminance(second)].sort((a, b) => a - b);
    return (high + 0.05) / (low + 0.05);
};
