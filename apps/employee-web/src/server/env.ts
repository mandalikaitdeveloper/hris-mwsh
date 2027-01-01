import "@tanstack/react-start/server-only";
import { z } from "zod";

const origin = z.url({ protocol: /^https?$/ });

const schema = z.object({
    API_URL: origin,
    WEB_SERVER_SECRET: z.string().min(32), // the API refuses a shorter one
    APP_NAME: z.string().default("HRIS Karyawan"), // BR41
    APP_ICON_DIR: z.string().optional(),
    APP_ENV: z.string().default("production"), // only another value gets the badge of the shell
    HR_APP_URL: origin,
    EMPLOYEE_APP_URL: origin,
    PORT: z
        .string()
        .regex(/^\d{1,5}$/)
        .optional(), // Nitro reads it
});

// An empty line of `.env` means "not set", not an empty value.
const set = Object.fromEntries(Object.entries(process.env).filter(([, value]) => value !== ""));

/** Every variable of this app. The server stops with the name of a missing one (FS13). */
export const env = schema.parse(set);
