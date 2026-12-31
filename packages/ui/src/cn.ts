import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

export const cn = (...inputs: ClassValue[]) => twMerge(clsx(inputs));

/** DS-A02: the ring has less than 3:1 on a card, so the focused control also changes its border. */
export const focusRing = "outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-ring";
