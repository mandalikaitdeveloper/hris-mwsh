import { useMutation } from "@tanstack/react-query";

/** The name holds no name of a file of the person (FS11). */
function save(blob: Blob, name: string) {
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = name;
    link.click();
    URL.revokeObjectURL(url);
}

/** A file of the API. The callback of one call is skipped after the page closed, so a late file lands nowhere. */
export function useDownload(call: () => Promise<Response>, name: string) {
    const read = useMutation({ mutationFn: async () => (await call()).blob() });
    return {
        start: () => read.mutate(undefined, { onSuccess: (blob) => save(blob, name) }),
        busy: read.isPending,
        error: read.error,
    };
}
