/** The storage speaks https. Only this machine may do without (ADR 0024). Anything else gets no file and no image (FS03). */
export function isStorageAddress(address: string) {
    if (!URL.canParse(address)) return false;
    const { protocol, hostname } = new URL(address);
    return protocol === "https:" || (protocol === "http:" && ["127.0.0.1", "[::1]", "localhost"].includes(hostname));
}
