import { formatNumber } from "@hris/web-core/format";
import { RotateCw } from "lucide-react";
import { type RefObject, useEffect, useEffectEvent, useRef } from "react";
import { Alert } from "./alert";
import { Button } from "./button";

/** The place in an infinite list (ADR 0004): no total and no page number. */
export type Feed = {
    /** The loaded rows. */
    count: number;
    hasMore: boolean;
    /** The next page loads. */
    loading: boolean;
    /** The next page failed. The rows stay. */
    failed: boolean;
    /** Loads the next page, also after a failed one. */
    onMore: () => void;
    text: { loaded: (count: string) => string; loading: string; more: string; failed: string };
};

type Props = {
    feed: Feed;
    /** The rows on the screen. A change of them observes the new last row. */
    rows: readonly unknown[];
    /** Old rows are on the screen, so their end asks for nothing. */
    paused: boolean;
    table: RefObject<HTMLTableElement | null>;
};

export function FeedBar({ feed, rows, paused, table }: Props) {
    const { count, hasMore, loading, failed, onMore, text } = feed;
    const counter = useRef<HTMLParagraphElement>(null);
    const more = useRef<HTMLButtonElement>(null);
    const asked = useRef(false);
    const arrive = useEffectEvent(onMore);
    const auto = hasMore && !loading && !failed && !paused;

    // The last row, not a mark below the table: the rows scroll inside their own box. A new observer reports at once, so
    // the next page also loads when a page does not fill the screen.
    useEffect(() => {
        const last = auto && table.current?.querySelector("tbody > tr:last-child");
        if (!last) return;
        const observer = new IntersectionObserver((entries) => {
            if (!entries.some(({ isIntersecting }) => isIntersecting)) return;
            observer.disconnect(); // one page per arrival
            arrive();
        });
        observer.observe(last);
        return () => observer.disconnect();
    }, [auto, rows, table]);

    // "Muat Lagi" goes away with the last page, so the focus moves to the count (DS-A07).
    useEffect(() => {
        if (!hasMore && asked.current && document.activeElement === document.body) counter.current?.focus();
    }, [hasMore]);

    const off = loading || failed;
    const ask = () => {
        asked.current = true;
        onMore();
    };
    return (
        <div className="flex flex-col items-center gap-2">
            {failed && !loading && (
                <Alert>
                    {text.failed}
                    <Button
                        variant="outline"
                        onClick={() => {
                            // The message goes away with the retry, so the focus moves first (DS-A07).
                            more.current?.focus();
                            ask();
                        }}
                    >
                        <RotateCw aria-hidden />
                        Coba Lagi
                    </Button>
                </Alert>
            )}
            <p
                ref={counter}
                tabIndex={-1}
                aria-live="polite"
                className="text-help text-muted-foreground tabular-nums outline-hidden"
            >
                {text.loaded(formatNumber(count))}
            </p>
            {loading && <p className="text-help text-muted-foreground">{text.loading}</p>}
            {hasMore && (
                // Hidden until the keyboard reaches it: a pointer loads by scrolling.
                <div className="sr-only focus-within:not-sr-only">
                    <Button
                        ref={more}
                        variant="outline"
                        size="sm"
                        // `aria-disabled` and not `disabled`: the button keeps the focus while a page loads (DS-A07).
                        aria-disabled={off}
                        className="aria-disabled:cursor-default aria-disabled:opacity-50 aria-disabled:hover:bg-card"
                        onClick={() => !off && ask()}
                    >
                        {text.more}
                    </Button>
                </div>
            )}
        </div>
    );
}
