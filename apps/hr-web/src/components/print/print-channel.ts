/**
 * The request of a print goes from the list to its print tab. It can hold a search text and the ids of people, so it is
 * never in the address or in a browser store (FS11, FS14). The address holds the random name of the channel only.
 */
const READY = "ready";
const channelOf = (name: string) => new BroadcastChannel(`hris-print-${name}`);

/** The list side: each "ready" gets the request of the click. */
export function offerPrint(request: object, name: string = crypto.randomUUID()) {
    const channel = channelOf(name);
    channel.onmessage = ({ data }: MessageEvent<unknown>) => {
        if (data === READY) channel.postMessage(request);
    };
    return { name, close: () => channel.close() };
}

/** The side of the print tab. It hears whatever the channel carries, so the caller checks each answer. */
export function askPrint(name: string, onAnswer: (answer: unknown) => void) {
    const channel = channelOf(name);
    channel.onmessage = ({ data }: MessageEvent<unknown>) => onAnswer(data);
    channel.postMessage(READY);
    return () => channel.close();
}
