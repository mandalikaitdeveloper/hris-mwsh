import { type FetchQueryOptions, noop, type QueryClient, type QueryKey } from "@tanstack/react-query";
import { createIsomorphicFn } from "@tanstack/react-start";

const waitOnServer = createIsomorphicFn()
    .server((answer: Promise<unknown>): Promise<unknown> | undefined => answer)
    .client(() => undefined);

/**
 * For a loader that fills a list. The server waits, so the HTML holds the rows and hydration finds the same data.
 * The browser does not wait: the page opens at once and the table shows its own loading state.
 * The component reads the error from its `useQuery`.
 */
export const startQuery = <T, E, D, K extends QueryKey>(client: QueryClient, options: FetchQueryOptions<T, E, D, K>) =>
    waitOnServer(client.query(options).catch(noop));
