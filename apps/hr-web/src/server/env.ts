import "@tanstack/react-start/server-only";
import { z } from "zod";

const origin = z.url({ protocol: /^https?$/ });

/**
 * It goes into the Content Security Policy, so it is one origin with the path of one bucket: no wildcard, no `;`. A
 * provider can serve the buckets of strangers from the same origin. With the last slash, a policy allows everything below
 * the path. The storage needs https, except on this machine (ADR 0024).
 */
const storageBucket = z
    .string()
    .regex(
        /^(?:https:\/\/[a-z0-9.-]+|http:\/\/(?:127\.0\.0\.1|localhost))(?::\d{1,5})?\/[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]\/$/,
        "needs an origin with the path of the bucket and a last slash: https, or http on this machine",
    );

const schema = z.object({
    API_URL: origin,
    WEB_SERVER_SECRET: z.string().min(32), // the API refuses a shorter one
    APP_NAME: z.string().default("HRIS"), // BR41
    APP_ICON_DIR: z.string().optional(),
    APP_ENV: z.string().default("production"), // only another value gets the badge of the shell
    HR_APP_URL: origin,
    EMPLOYEE_APP_URL: origin,
    /** The bucket where the browser sends a file and reads a logo. Without it, an upload shows its error state. */
    FILE_STORAGE_ORIGIN: storageBucket.optional(),
    PORT: z
        .string()
        .regex(/^\d{1,5}$/)
        .optional(), // Nitro reads it
});

// An empty line of `.env` means "not set", not an empty value.
const set = Object.fromEntries(Object.entries(process.env).filter(([, value]) => value !== ""));

/** Every variable of this app. The server stops with the name of a missing one (FS13). */
export const env = schema.parse(set);
