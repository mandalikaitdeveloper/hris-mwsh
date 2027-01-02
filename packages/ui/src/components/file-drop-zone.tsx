import { formatNumber } from "@hris/web-core/format";
import { UI_TEXT } from "@hris/web-core/messages";
import { CircleAlert, FileText, FileUp, LoaderCircle, Upload } from "lucide-react";
import { type DragEvent, type ReactNode, useEffect, useId, useRef, useState } from "react";
import { cn } from "../cn";
import { Button } from "./button";

export type FileDropZoneMessages = { kind: string; several: string; tooLarge: string };

const MESSAGES: FileDropZoneMessages = {
    kind: UI_TEXT.fileKind,
    several: UI_TEXT.fileSeveral,
    tooLarge: UI_TEXT.fileTooLarge,
};

export type FileDropZoneProps = {
    /** The name of the field. */
    label: string;
    /** The accepted kinds, as the `accept` attribute of an input: ".txt,application/pdf,image/*". */
    accept: string;
    /** The largest file in bytes. This is a help for the person: the server decides. */
    maxBytes: number;
    file: File | null;
    /** `null`: a refused choice takes the earlier file away, so nobody acts on a file they did not mean. */
    onFileChange: (file: File | null) => void;
    messages?: Partial<FileDropZoneMessages>;
    help?: ReactNode;
    /** A message of the caller, for example a refusal of the server. */
    error?: string;
    /** The file is on its way or is read: no new file, and a spinner. */
    busy?: boolean;
    disabled?: boolean;
    className?: string;
};

function accepts(accept: string, file: File) {
    const name = file.name.toLowerCase();
    return accept.split(",").some((part) => {
        const rule = part.trim().toLowerCase();
        if (rule.startsWith(".")) return name.endsWith(rule);
        if (rule.endsWith("/*")) return file.type.startsWith(rule.slice(0, -1));
        return file.type === rule;
    });
}

const rounded = (value: number) => formatNumber(Math.round(value * 10) / 10);

function fileSize(bytes: number) {
    if (bytes < 1024) return `${formatNumber(bytes)} byte`;
    if (bytes < 1024 * 1024) return `${rounded(bytes / 1024)} KB`;
    return `${rounded(bytes / (1024 * 1024))} MB`;
}

const holdsFiles = (data: DataTransfer | null) => data?.types.includes("Files") ?? false;

/** A browser opens a dropped file in the tab. While a zone shows, a file that misses it does nothing. */
function useNoFileNavigation() {
    useEffect(() => {
        const refuse = (event: globalThis.DragEvent) => {
            // `defaultPrevented`: a drop target took the file already, and it owns the effect.
            if (event.defaultPrevented || !holdsFiles(event.dataTransfer)) return;
            event.preventDefault();
            if (event.dataTransfer) event.dataTransfer.dropEffect = "none";
        };
        window.addEventListener("dragover", refuse);
        window.addEventListener("drop", refuse);
        return () => {
            window.removeEventListener("dragover", refuse);
            window.removeEventListener("drop", refuse);
        };
    }, []);
}

/**
 * One file, by a drag, a press, or the keyboard (DS-N03). A hidden file input stays the base, so the file dialog and
 * the camera of a phone work. One button serves the keyboard, a screen reader, and a press anywhere in the zone.
 */
export function FileDropZone(props: FileDropZoneProps) {
    const { label, accept, maxBytes, file, onFileChange, help, error, busy = false, disabled = false } = props;
    const id = useId();
    const input = useRef<HTMLInputElement>(null);
    const [refusal, setRefusal] = useState<keyof FileDropZoneMessages>();
    const [over, setOver] = useState(false);
    useNoFileNavigation();

    const blocked = busy || disabled;
    const message = refusal ? { ...MESSAGES, ...props.messages }[refusal] : error;
    const described = [help && `${id}-help`, message && `${id}-error`].filter(Boolean).join(" ") || undefined;

    function refuse(reason: keyof FileDropZoneMessages) {
        setRefusal(reason);
        onFileChange(null);
    }

    function take(files: FileList | null) {
        const chosen = files?.[0];
        if (!chosen || blocked) return;
        if (files.length > 1) return refuse("several");
        if (!accepts(accept, chosen)) return refuse("kind");
        if (chosen.size > maxBytes) return refuse("tooLarge");
        setRefusal(undefined);
        onFileChange(chosen);
    }

    function drag(event: DragEvent) {
        if (!holdsFiles(event.dataTransfer)) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = blocked ? "none" : "copy";
        setOver(!blocked);
    }

    const Icon = busy ? LoaderCircle : file ? FileText : FileUp;
    return (
        <div
            role="group"
            aria-labelledby={`${id}-label`}
            aria-busy={busy || undefined}
            className={cn("flex min-w-0 flex-col gap-2 wrap-anywhere", props.className)}
        >
            <p id={`${id}-label`} className="text-label font-medium text-foreground">
                {label}
            </p>
            <input
                ref={input}
                type="file"
                accept={accept}
                disabled={blocked}
                className="hidden"
                tabIndex={-1}
                aria-label={label}
                onChange={({ target }) => {
                    take(target.files);
                    target.value = ""; // the same file can be chosen again
                }}
            />
            <div
                data-testid="drop-target"
                onDragEnter={drag}
                onDragOver={drag}
                onDragLeave={({ currentTarget, relatedTarget }) => {
                    if (!currentTarget.contains(relatedTarget as Node | null)) setOver(false);
                }}
                onDrop={(event) => {
                    if (!holdsFiles(event.dataTransfer)) return;
                    event.preventDefault();
                    setOver(false);
                    take(event.dataTransfer.files);
                }}
                className={cn(
                    "relative flex min-w-0 flex-col items-center gap-3 rounded-md border border-dashed border-input bg-card p-6 text-center",
                    disabled && "bg-muted",
                    over && "border-solid border-primary bg-primary/10",
                )}
            >
                <Icon
                    aria-hidden
                    className={cn("size-8 shrink-0 text-muted-foreground", busy && "motion-safe:animate-spin")}
                />
                {!file && <p className="text-body text-muted-foreground">{UI_TEXT.fileDrop}</p>}
                <div role="status" className="flex max-w-full min-w-0 flex-col">
                    {file && (
                        <>
                            <span className="text-body font-semibold text-foreground">{file.name}</span>
                            <span className="text-help text-muted-foreground">{fileSize(file.size)}</span>
                        </>
                    )}
                </div>
                {/* `after:` stretches the press area of the button over the whole zone, without a second control. */}
                <Button
                    variant="outline"
                    disabled={blocked}
                    aria-describedby={described}
                    onClick={() => input.current?.click()}
                    className="after:absolute after:inset-0 after:cursor-pointer"
                >
                    <Upload aria-hidden />
                    {file ? "Ganti Berkas" : "Pilih Berkas"}
                </Button>
            </div>
            {help && (
                <p id={`${id}-help`} className="text-help text-muted-foreground">
                    {help}
                </p>
            )}
            {message && (
                <p id={`${id}-error`} role="alert" className="flex items-start gap-2 text-help text-destructive">
                    <CircleAlert aria-hidden className="mt-px size-4.5 shrink-0" />
                    <span className="min-w-0">{message}</span>
                </p>
            )}
        </div>
    );
}
