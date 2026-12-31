import type { LucideIcon } from "lucide-react";
import { IconTitle } from "@hris/ui/icon-title";
import { UI_TEXT } from "@hris/web-core/messages";
import { CardPage } from "#/components/layout/card-page";

/** The pages of the change are outside the sign-in layout, so they bring the card (ui.md: sign-in floorplan). */
export const SwitchWait = ({ icon }: { icon: LucideIcon }) => (
    <CardPage>
        <IconTitle icon={icon}>
            {/* The title of the page (DS-F06), which a screen reader also hears as a wait. */}
            <h1 className="text-2xl font-bold tracking-tight">
                <span role="status">{UI_TEXT.switching}</span>
            </h1>
        </IconTitle>
    </CardPage>
);
