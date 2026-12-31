import { cn } from "@hris/ui/cn";
import { useHydrated } from "@tanstack/react-router";
import { useState } from "react";
import { companyInitials } from "#/lib/initials";
import { isStorageAddress } from "../company.storage";

type Props = { name: string; url: string | null; className?: string };

/**
 * The logo of a Company, or its initials without one (BR8). The name beside it says the same, so a screen reader skips it.
 * An address lives 30 minutes at most, so one that does not load falls back too.
 */
export function CompanyLogo({ name, url, className }: Props) {
    const hydrated = useHydrated(); // an image that fails before React listens would stay broken
    const [broken, setBroken] = useState<string>();
    const box = cn("size-8 shrink-0 rounded-md", className);
    if (hydrated && url && url !== broken && isStorageAddress(url))
        return <img src={url} alt="" className={cn(box, "bg-card object-contain")} onError={() => setBroken(url)} />;
    return (
        <span
            aria-hidden
            className={cn("grid place-items-center bg-secondary text-xs font-bold text-secondary-foreground", box)}
        >
            {companyInitials(name)}
        </span>
    );
}
