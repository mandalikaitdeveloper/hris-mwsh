/** The head of a page: "<Halaman> · <APP_NAME>". The name comes from the loader of the root route (AC57). */
export function pageHead(page: string, matches: readonly { loaderData?: unknown }[]) {
    const { name } = (matches[0]?.loaderData ?? {}) as { name?: string }; // reason: the root match has no type here
    return { meta: [{ title: name ? `${page} · ${name}` : page }] };
}
