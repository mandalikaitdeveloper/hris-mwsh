import { cn } from "@hris/ui/cn";
import { count } from "../organization.labels";

/** "n orang" beside a role name. It stays on one line, so a long name beside it wraps. */
export function PeopleCount({ people, className }: { people: number; className?: string }) {
    return <span className={cn("shrink-0 whitespace-nowrap", className)}>{count.people(people)}</span>;
}
