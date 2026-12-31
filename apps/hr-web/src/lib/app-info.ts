import { createServerFn } from "@tanstack/react-start";
import { env } from "#/server/env";

// public: the sign-in page shows the name of the deployment (AC57). It reads the environment at each start, not at build.
export const appInfoFn = createServerFn().handler(() => ({ name: env.APP_NAME, environment: env.APP_ENV }));
