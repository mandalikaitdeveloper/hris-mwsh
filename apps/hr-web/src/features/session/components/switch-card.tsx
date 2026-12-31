import type { LucideIcon } from "lucide-react";
import { IconTitle } from "@hris/ui/icon-title";
import { UI_TEXT } from "@hris/web-core/messages";
import { CardPage } from "#/components/layout/card-page";

/** The pages of the change are outside the sign-in layout, so they bring the card (ui.md: sign-in floorplan). */
export const SwitchWait = ({ icon }: { icon: LucideIcon }) => (
    <CardPage>
        <IconTitle icon={icon}>
            <p role="status">{UI_TEXT.switching}</p>
        </IconTitle>
    </CardPage>
);
