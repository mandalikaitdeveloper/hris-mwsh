import { serverOptions } from "@hris/web-core/server-entry";

/**
 * Nitro finds this file by its name and takes the options of the server from it. An upload of 1 MB and 16 KB for the
 * frame of the form pass. `src/start.ts` keeps 64 KB for every path that is no upload.
 */
export default serverOptions(1024 * 1024 + 16 * 1024);
