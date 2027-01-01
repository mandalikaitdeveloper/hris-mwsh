import { UI_TEXT } from "@hris/web-core/messages";
import { Frame } from "#/components/layout/frame";

/** The wait of a change between the apps. The title says it; the line below repeats it for a screen reader. */
export const SwitchWait = () => (
    <Frame title={UI_TEXT.switching}>
        <p role="status" className="sr-only">
            {UI_TEXT.switching}
        </p>
    </Frame>
);
