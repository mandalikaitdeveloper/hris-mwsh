import { Check, ChevronsUpDown, type LucideIcon, Search } from "lucide-react";
import { Popover } from "radix-ui";
import {
    type ComponentProps,
    type KeyboardEvent,
    type ReactNode,
    useEffect,
    useEffectEvent,
    useId,
    useState,
} from "react";
import { cn, focusRing } from "../cn";
import { Button } from "./button";
import { FieldBox, fieldPadding } from "./field-box";
import { Input } from "./input";

/** `hint` is the second line of a choice from another module, for example a code. The search finds it too. */
export type SearchOption = {
    value: string;
    label: string;
    icon?: LucideIcon;
    /** Stands in place of `icon`, for example a logo. It is decoration: the label says the name. Fill a box of 24px. */
    picture?: ReactNode;
    hint?: string;
};

type Props = {
    /** The name of the choice. The button says it with the current value. */
    label: string;
    /** The name of the search field, and its placeholder. */
    searchLabel: string;
    /** The text of the button while `value` names no option. */
    placeholder?: string;
    /** The value that the button shows while `value` names no option, for a caller that keeps `value` empty. */
    valueText?: string;
    emptyText: string;
    value: string;
    onChange: (value: string) => void;
    options: SearchOption[];
    /**
     * The server searches: it hears each text, and `options` holds the found ones. The caller waits before it asks. A
     * close with a text ends the search with "", also when the page goes away below the open list, as Back does.
     */
    onSearch?: (text: string) => void;
    /** The answer of `onSearch` is on its way. */
    busy?: boolean;
    /** Stands below the list in place of `emptyText`: loading, a failed read with its retry, or a note on the results. */
    status?: ReactNode;
    /** A separate entry above the list. The filter keeps it (DS-HR02). */
    pinned?: SearchOption;
    className?: string;
    /** Opens the list when the choice appears, for a caller whose button asked for it. */
    defaultOpen?: boolean;
    /** More classes for the plain text of one entry, for example its color on a dark surface. */
    plainClassName?: string;
    /**
     * Makes it the control of a form field (`ComboboxField`): id, ARIA, ref, and blur of the trigger. A field always
     * offers its options, also when there is one only.
     */
    trigger?: ComponentProps<"button">;
};

/** The box has a fixed size, so nothing jumps while an image loads. */
function Mark({ icon: Icon, picture }: Pick<SearchOption, "icon" | "picture">) {
    if (picture)
        return (
            <span aria-hidden className="grid size-6 shrink-0 place-items-center overflow-hidden">
                {picture}
            </span>
        );
    return Icon && <Icon aria-hidden className="size-4 shrink-0" />;
}

const reveal = (node: HTMLElement | null) => node?.scrollIntoView({ block: "nearest" });

/** A searchable choice: the combobox pattern on a popover (DS-A09). It holds no value of its own. */
export function SearchChoice(props: Props) {
    const { label, searchLabel, emptyText, value, onChange, options, pinned, className, plainClassName, trigger } =
        props;
    const { placeholder = "", valueText, onSearch, busy = false, defaultOpen = false, status } = props;
    const id = useId();
    const [open, setOpen] = useState(defaultOpen);
    const [query, setQuery] = useState("");
    const [pointed, setActive] = useState(0);
    // An answer of the server may leave the chosen option out. The button still names it.
    const [known, setKnown] = useState<SearchOption>();
    const endSearch = useEffectEvent(() => {
        if (query) onSearch?.("");
    });
    useEffect(() => () => endSearch(), []);

    const all = pinned ? [pinned, ...options] : options;
    const listed = all.find((option) => option.value === value);
    if (listed && (listed.value !== known?.value || listed.label !== known.label)) setKnown(listed);
    const chosen = listed ?? (onSearch && known?.value === value ? known : undefined);
    const named = chosen?.label ?? valueText;
    const current = named ?? placeholder;
    // With one entry there is nothing to choose. The text keeps the box of the button, so nothing around it jumps.
    const only = !trigger && !onSearch && all.length === 1 ? all[0] : undefined;
    if (only)
        return (
            <span
                data-testid="only-choice"
                className={cn(
                    "flex min-h-10 min-w-0 items-center gap-2 rounded-md border border-transparent px-4 py-2 text-body font-semibold wrap-anywhere",
                    className,
                    plainClassName,
                )}
            >
                <Mark {...only} />
                <span>{only.label}</span>
            </span>
        );

    const matches = (text: string) =>
        onSearch
            ? options
            : options.filter((option) =>
                  `${option.label} ${option.hint ?? ""}`.toLowerCase().includes(text.trim().toLowerCase()),
              );
    const found = matches(query);
    const shown = pinned ? [pinned, ...found] : found;
    const active = Math.max(0, Math.min(pointed, shown.length - 1)); // a new answer can be shorter

    const toggle = (next: boolean) => {
        setOpen(next);
        if (query) onSearch?.("");
        setQuery("");
        setActive(
            Math.max(
                0,
                all.findIndex((option) => option.value === value),
            ),
        );
    };
    // Radix opens a popover with a click only, and a combobox opens with the arrows too.
    const openWithArrow = (event: KeyboardEvent) => {
        if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
        event.preventDefault(); // else the page scrolls
        toggle(true);
    };
    const search = (text: string) => {
        setQuery(text);
        onSearch?.(text);
        // Point at the first match, so Enter takes what the person typed for.
        setActive(pinned && matches(text).length > 0 ? 1 : 0);
    };
    const choose = (option: SearchOption) => {
        toggle(false);
        if (option.value !== value) onChange(option.value);
    };
    const move = (step: number) => setActive((active + step + shown.length) % Math.max(1, shown.length));
    const optionId = (index: number) => `${id}-${index}`;

    return (
        // In a sheet or dialog, only a modal popover lets the wheel scroll its list.
        <Popover.Root open={open} onOpenChange={toggle} modal={trigger !== undefined}>
            <Popover.Trigger asChild>
                <Button
                    variant="outline"
                    // `aria-required` and `aria-invalid` belong to a combobox, not to a button.
                    {...(trigger && {
                        role: "combobox",
                        onKeyDown: openWithArrow,
                        ...trigger,
                        // The open list takes the focus. That does not leave the field.
                        onBlur: (event) => {
                            if (!open) trigger.onBlur?.(event);
                        },
                    })}
                    aria-label={`${label}: ${current}`}
                    className={cn(
                        "justify-between",
                        trigger && "h-9 min-h-9 w-full px-3 text-field font-normal aria-invalid:border-destructive",
                        className,
                    )}
                >
                    <span className="flex min-w-0 items-center gap-2">
                        {chosen?.picture && <Mark picture={chosen.picture} />}
                        <span className={cn("truncate", named === undefined && "text-muted-foreground")}>
                            {current}
                        </span>
                    </span>
                    <ChevronsUpDown aria-hidden className="size-4 text-muted-foreground" />
                </Button>
            </Popover.Trigger>
            <Popover.Portal>
                <Popover.Content
                    align="start"
                    sideOffset={4}
                    aria-label={label}
                    className={cn(
                        "flex w-64 max-w-[calc(100vw-2rem)] flex-col gap-1 rounded-md border border-border bg-popover p-1 text-popover-foreground shadow-elevated",
                        // The list of a form field is as wide as its field, so a long label needs fewer lines.
                        trigger && "w-(--radix-popover-trigger-width) min-w-64",
                    )}
                >
                    <FieldBox icon={Search}>
                        <Input
                            role="combobox"
                            placeholder={searchLabel}
                            className={fieldPadding(true)}
                            aria-label={searchLabel}
                            aria-expanded
                            aria-controls={`${id}-list`}
                            aria-activedescendant={shown.length > 0 ? optionId(active) : undefined}
                            aria-autocomplete="list"
                            autoComplete="off"
                            value={query}
                            onChange={(event) => search(event.target.value)}
                            onKeyDown={(event) => {
                                if (event.key === "ArrowDown" || event.key === "ArrowUp") {
                                    event.preventDefault();
                                    move(event.key === "ArrowDown" ? 1 : -1);
                                }
                                if (event.key === "Enter" && !event.nativeEvent.isComposing) {
                                    event.preventDefault();
                                    const option = shown[active];
                                    if (option) choose(option);
                                }
                            }}
                        />
                    </FieldBox>
                    <div
                        id={`${id}-list`}
                        role="listbox"
                        aria-label={label}
                        aria-busy={busy || undefined}
                        className={cn("max-h-60 overflow-y-auto", busy && "opacity-60")}
                    >
                        {shown.map((option, index) => (
                            <button
                                key={option.value}
                                ref={index === active ? reveal : undefined}
                                id={optionId(index)}
                                type="button"
                                role="option"
                                aria-selected={option.value === value}
                                // The focus stays in the search field; `aria-activedescendant` names the option.
                                tabIndex={-1}
                                onClick={() => choose(option)}
                                onPointerMove={() => setActive(index)}
                                className={cn(
                                    "flex min-h-9 w-full items-center justify-between gap-2 rounded-md px-3 text-left text-body",
                                    index === active && "bg-accent text-accent-foreground outline-hidden",
                                    pinned?.value === option.value && "border-b border-border",
                                    focusRing,
                                )}
                            >
                                <span className="flex min-w-0 items-center gap-2">
                                    <Mark {...option} />
                                    <span className="min-w-0 wrap-anywhere">
                                        {option.label}
                                        {option.hint && (
                                            <span
                                                className={cn(
                                                    "block text-help",
                                                    // Muted text has less than 4.5:1 on the highlight.
                                                    index !== active && "text-muted-foreground",
                                                )}
                                            >
                                                {option.hint}
                                            </span>
                                        )}
                                    </span>
                                </span>
                                {option.value === value && <Check aria-hidden className="size-4 shrink-0" />}
                            </button>
                        ))}
                    </div>
                    {status ??
                        (found.length === 0 && !busy && (
                            <p role="status" className="px-3 py-2 text-body text-muted-foreground">
                                {emptyText}
                            </p>
                        ))}
                </Popover.Content>
            </Popover.Portal>
        </Popover.Root>
    );
}
