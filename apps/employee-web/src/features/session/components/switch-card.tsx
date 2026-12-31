import { IconTitle } from "@hris/ui/icon-title";
import { UI_TEXT } from "@hris/web-core/messages";
import { LogIn } from "lucide-react";
import { SignInCard } from "#/components/layout/sign-in-card";
import { PageTitle } from "./page-title";

/** The pages of the change are outside the sign-in layout, so they draw its card themselves. */
export const SwitchWait = () => (
    <SignInCard>
        <IconTitle icon={LogIn}>
            <div role="status">
                <PageTitle>{UI_TEXT.switching}</PageTitle>
            </div>
        </IconTitle>
    </SignInCard>
);
