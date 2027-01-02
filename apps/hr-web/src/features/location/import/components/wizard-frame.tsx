import { Button } from "@hris/ui/button";
import { Stepper } from "@hris/ui/stepper";
import type { ActiveContext } from "@hris/web-core/active-context";
import { Link } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { type ReactNode, useEffect, useRef } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import { PageTitle } from "#/components/layout/page-title";
import { IMPORT_TEXT } from "../import.labels";
import { listLink } from "../import.route";

type Props = { context: ActiveContext; step: 0 | 1 | 2; hint?: string; children: ReactNode };

/** The title and the three steps of both pages of the wizard (DS-F05). A new page or step takes the focus (DS-A07). */
export function WizardFrame({ context, step, hint, children }: Props) {
    const title = useRef<HTMLHeadingElement>(null);
    useEffect(() => title.current?.focus(), [step]);
    return (
        <div className="flex w-full flex-col gap-5">
            <Button asChild variant="ghost" size="sm" className="-ml-3 self-start">
                <Link {...listLink(context)}>
                    <ArrowLeft aria-hidden />
                    {IMPORT_TEXT.back}
                </Link>
            </Button>
            <PageTitle titleRef={title} title={IMPORT_TEXT.title} badge={<ContextBadge />} hint={hint} />
            <Stepper label={IMPORT_TEXT.stepsName} steps={[...IMPORT_TEXT.steps]} current={step} />
            {children}
        </div>
    );
}
