import { Check, ChevronsUpDown, type LucideIcon, Search } from "lucide-react";
import { Popover } from "radix-ui";
import { useId, useState } from "react";
import { cn, focusRing } from "../cn";
import { Button } from "./button";
import { FieldBox, fieldPadding } from "./field-box";
import { Input } from "./input";

type Option = { value: string; label: string; icon?: LucideIcon };

type Props = {
    /** The name of the choice. The button says it with the current value. */
    label: string;
    /** The name of the search field, and its placeholder. */
    searchLabel: string;
    /** The text of the button while `value` names no option. */
    placeholder?: string;
    emptyText: string;
    value: string;
    onChange: (value: string) => void;
    options: Option[];
    /** A separate entry above the list. The filter keeps it (DS-HR02). */
    pinned?: Option;
    className?: string;
    /** More classes for the plain text of one entry, for example its color on a dark surface. */
    plainClassName?: string;
};

const reveal = (node: HTMLElement | null) => node?.scrollIntoView({ block: "nearest" });

/** A searchable choice: the combobox pattern on a popover (DS-A09). It holds no value of its own. */
export function SearchChoice(props: Props) {
    const { label, searchLabel, emptyText, value, onChange, options, pinned, className, plainClassName } = props;
    const { placeholder = "" } = props;
    const id = useId();
    const [open, setOpen] = useState(false);
    const [query, setQuery] = useState("");
    const [active, setActive] = useState(0);

    const all = pinned ? [pinned, ...options] : options;
    const current = all.find((option) => option.value === value)?.label ?? placeholder;
    // With one entry there is nothing to choose. The text keeps the box of the button, so nothing around it jumps.
    const only = all.length === 1 ? all[0] : undefined;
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
                {only.icon && <only.icon aria-hidden className="size-4 shrink-0" />}
                <span>{only.label}</span>
            </span>
        );

    const matches = (text: string) =>
        options.filter((option) => option.label.toLowerCase().includes(text.trim().toLowerCase()));
    const found = matches(query);
    const shown = pinned ? [pinned, ...found] : found;

    const toggle = (next: boolean) => {
        setOpen(next);
        setQuery("");
        setActive(
            Math.max(
                0,
                all.findIndex((option) => option.value === value),
            ),
        );
    };
    const search = (text: string) => {
        setQuery(text);
        // Point at the first match, so Enter takes what the person typed for.
        setActive(pinned && matches(text).length > 0 ? 1 : 0);
    };
    const choose = (option: Option) => {
        toggle(false);
        if (option.value !== value) onChange(option.value);
    };
    const move = (step: number) => setActive((active + step + shown.length) % Math.max(1, shown.length));
    const optionId = (index: number) => `${id}-${index}`;

    return (
        <Popover.Root open={open} onOpenChange={toggle}>
            <Popover.Trigger asChild>
                <Button
                    variant="outline"
                    aria-label={`${label}: ${current}`}
                    className={cn("justify-between", className)}
                >
                    <span className="truncate">{current}</span>
                    <ChevronsUpDown aria-hidden className="size-4 text-muted-foreground" />
                </Button>
            </Popover.Trigger>
            <Popover.Portal>
                <Popover.Content
                    align="start"
                    sideOffset={4}
                    aria-label={label}
                    className="flex w-64 max-w-[calc(100vw-2rem)] flex-col gap-1 rounded-md border border-border bg-popover p-1 text-popover-foreground shadow-elevated"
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
                    <div id={`${id}-list`} role="listbox" aria-label={label} className="max-h-60 overflow-y-auto">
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
                                    {option.icon && <option.icon aria-hidden className="size-4 shrink-0" />}
                                    {option.label}
                                </span>
                                {option.value === value && <Check aria-hidden className="size-4 shrink-0" />}
                            </button>
                        ))}
                    </div>
                    {found.length === 0 && (
                        <p role="status" className="px-3 py-2 text-body text-muted-foreground">
                            {emptyText}
                        </p>
                    )}
                </Popover.Content>
            </Popover.Portal>
        </Popover.Root>
    );
}
