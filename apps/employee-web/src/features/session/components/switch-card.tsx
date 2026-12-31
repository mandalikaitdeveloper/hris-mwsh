import { UI_TEXT } from "@hris/web-core/messages";
import { SignInCard } from "#/components/layout/sign-in-card";

/** The pages of the change are outside the sign-in layout, so they draw its card themselves. */
export const SwitchWait = () => (
    <SignInCard>
        <p role="status">{UI_TEXT.switching}</p>
    </SignInCard>
);
