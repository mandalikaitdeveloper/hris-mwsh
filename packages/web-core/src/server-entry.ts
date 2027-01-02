/**
 * The server options of both web servers, which each `server.ts` hands to Nitro. It has no `fetch`, so the app of
 * Start still answers every request.
 *
 * The server reads a body before the validator of a server function runs, so a large body must stop here (S06). Forms
 * send a few fields. An app with an upload takes a higher limit here, and then its first request middleware keeps
 * 64 KB for every other path.
 */
export const serverOptions = (maxRequestBodySize: number) => ({ maxRequestBodySize });

export default serverOptions(64 * 1024);
