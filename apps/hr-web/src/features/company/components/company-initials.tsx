import { initials } from "#/lib/initials";

/** Stands for the logo (BR8). The name beside it says the same, so a screen reader skips it. */
export function CompanyInitials({ name }: { name: string }) {
    return (
        <span
            aria-hidden
            className="grid size-8 shrink-0 place-items-center rounded-md bg-secondary text-xs font-bold text-secondary-foreground"
        >
            {initials(name)}
        </span>
    );
}
