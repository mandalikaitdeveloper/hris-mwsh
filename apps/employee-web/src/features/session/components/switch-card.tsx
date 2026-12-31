import { UI_TEXT } from "@hris/web-core/messages";
import { BrandPage } from "#/components/layout/brand-page";

/** The wait screen of the change. The line for a screen reader also tells it that the app is at work (DS-M09). */
export const SwitchWait = () => (
    <BrandPage title={UI_TEXT.switching}>
        <p role="status" className="sr-only">
            {UI_TEXT.switching}
        </p>
    </BrandPage>
);
