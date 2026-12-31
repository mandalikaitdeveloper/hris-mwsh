/** Longer than the address lives (5 minutes), so a dead connection ends and the person can start again. */
const TIMEOUT_MS = 5 * 60_000 + 10_000;

/**
 * The one request of the browser that goes to the storage and not to our server (ADR 0024, FA02). It carries the file and
 * the headers of the API answer: no cookie and no referrer. The address opens for each person who has it, so it stays in
 * this call: no log, no cache, no error text. Answers whether the storage took the file.
 */
export async function sendLogo(file: File, { url, headers }: { url: string; headers: Record<string, string> }) {
    const answer = await fetch(url, {
        method: "PUT",
        body: file,
        headers,
        credentials: "omit",
        referrerPolicy: "no-referrer",
        redirect: "error",
        signal: AbortSignal.timeout(TIMEOUT_MS),
    });
    return answer.ok;
}
