import { useEffect, useRef } from "react";

/**
 * Runs `run` once per page, also in strict mode: the change between the apps must post exactly once. For work with the
 * address bar and a full page load, which are outside React.
 */
export function useRunOnce(run: () => void) {
    const done = useRef(false);
    useEffect(() => {
        if (done.current) return;
        done.current = true;
        run();
    });
}

/** Reads the fragment and takes it off the address, so no history and no screen keeps it (AB14). */
export function takeFragment() {
    const { hash, pathname, search } = window.location;
    window.history.replaceState(window.history.state, "", pathname + search);
    return hash;
}
