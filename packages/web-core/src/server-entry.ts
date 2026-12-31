/**
 * The server options of both web servers, which each `server.ts` hands to Nitro. It has no `fetch`, so the app of
 * Start still answers every request.
 *
 * The server reads a body before the validator of a server function runs, so a large body must stop here (S06). Forms
 * send a few fields. A later upload raises the limit for its own route only, never for the whole server.
 */
export default { maxRequestBodySize: 64 * 1024 };
