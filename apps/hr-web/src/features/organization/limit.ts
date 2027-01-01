/** Runs at most `max` tasks at once; the others wait in their order. Make one per screen, never one per module (FA07). */
export function createLimit(max: number) {
    let running = 0;
    const waiting: (() => void)[] = [];
    return async <T>(task: () => Promise<T>): Promise<T> => {
        if (running >= max) await new Promise<void>((resolve) => waiting.push(resolve));
        else running += 1;
        try {
            return await task();
        } finally {
            // The place goes to the next one directly, so a new caller cannot take it in between.
            const next = waiting.shift();
            if (next) next();
            else running -= 1;
        }
    };
}
