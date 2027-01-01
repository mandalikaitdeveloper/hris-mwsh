import { encode } from "uqr";

/** One SVG path, dark on the card with a quiet zone of 4 modules, so a phone camera reads it. */
export function QrCode({ value, labelledBy }: { value: string; labelledBy: string }) {
    const { data, size } = encode(value, { border: 4 });
    const path = data.flatMap((row, y) => row.map((dark, x) => (dark ? `M${x} ${y}h1v1h-1z` : ""))).join("");
    return (
        <svg
            role="img"
            aria-labelledby={labelledBy}
            viewBox={`0 0 ${size} ${size}`}
            shapeRendering="crispEdges"
            className="h-auto w-48 max-w-full bg-card"
        >
            <path d={path} className="fill-foreground" />
        </svg>
    );
}
