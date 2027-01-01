import tokens from "@hris/ui/styles.css?raw";

/** A color of the design, read from the tokens themselves, so no second copy can drift (FU02). */
const token = (name: string) => new RegExp(`--${name}: (#[0-9a-f]{6});`).exec(tokens)?.[1];

const icon = (size: string, pixels: number) => ({
    src: `/bff/icon/${size}`,
    sizes: `${pixels}x${pixels}`,
    type: "image/png",
});

/** `id` stays "/" for ever: a new value makes a second app on the phone. */
export const webManifest = (name: string) => ({
    id: "/",
    name,
    lang: "id",
    start_url: "/",
    scope: "/",
    display: "standalone",
    background_color: token("background"),
    theme_color: token("sidebar"),
    icons: [icon("192", 192), icon("512", 512), { ...icon("maskable-512", 512), purpose: "maskable" }],
});
