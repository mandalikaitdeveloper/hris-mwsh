import { type ClassValue, clsx } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";

// Without this list `text-body` reads as a color, and `cn` drops one of the two (DESIGN.md → Typography).
const twMerge = extendTailwindMerge({ extend: { theme: { text: ["title", "body", "field", "label", "help"] } } });

export const cn = (...inputs: ClassValue[]) => twMerge(clsx(inputs));

/**
 * DS-A02: the ring has less than 3:1 on a card, so the focused control also changes its border. Forced colors drop rings
 * and border colors: `outline-hidden` leaves them an outline, on the focused control only.
 */
export const focusRing =
    "focus-visible:outline-hidden focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-ring";
