import "@tanstack/react-start/server-only";
import { z } from "zod";

/** Every variable of this app. The server stops with the name of a missing one (FS13). */
export const env = z.object({ API_URL: z.url(), WEB_SERVER_SECRET: z.string().min(16) }).parse(process.env);
