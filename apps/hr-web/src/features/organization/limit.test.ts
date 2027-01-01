import { expect, test } from "vitest";
import { createLimit } from "./limit";

/** Reads that wait until the test answers them. */
function waiting() {
    const answers: (() => void)[] = [];
    const read = (limit: ReturnType<typeof createLimit>, fail = false) =>
        limit(
            () =>
                new Promise<void>((resolve, reject) => {
                    answers.push(() => (fail ? reject(new Error("x")) : resolve()));
                }),
        );
    return { answers, read };
}
const settle = () => new Promise((resolve) => setTimeout(resolve));

test("at most 4 run at once, and the next starts when one ends (L13)", async () => {
    const limit = createLimit(4);
    const { answers, read } = waiting();
    const all = Array.from({ length: 6 }, () => read(limit));
    await settle();
    expect(answers).toHaveLength(4);
    answers[0]?.();
    await settle();
    expect(answers).toHaveLength(5);
    for (let at = 1; at < 6; at += 1) {
        answers[at]?.();
        await settle();
    }
    await Promise.all(all);
});

test("a failed one frees its place and keeps its own error", async () => {
    const limit = createLimit(1);
    const { answers, read } = waiting();
    const first = read(limit, true);
    const second = read(limit);
    await settle();
    answers[0]?.();
    await expect(first).rejects.toThrow("x");
    await settle();
    answers[1]?.();
    await second;
});
