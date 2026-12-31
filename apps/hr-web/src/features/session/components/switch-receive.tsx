import { Building2 } from "lucide-react";
import { readSwitchFragment } from "@hris/web-core/switch-fragment";
import { createTabSync } from "@hris/web-core/tab-sync";
import { useQueryClient } from "@tanstack/react-query";
import { receiveSwitchFn } from "#/features/session/switch.functions";
import { TAB_APP } from "#/lib/tab-channel";
import { SwitchWait } from "./switch-card";
import { takeFragment, useRunOnce } from "./use-run-once";

/** Each failure looks the same, so nobody learns which check refused (AB15). */
const FAILED = "/login?reason=switch";

/** Step 3 of the change (ADR 0023). A full load leaves nothing of an earlier person in this tab. */
export function SwitchReceive() {
    const queries = useQueryClient();

    useRunOnce(async () => {
        const values = readSwitchFragment(takeFragment());
        if (!values) return window.location.replace(FAILED);
        try {
            const step = await receiveSwitchFn({ data: values });
            if (!step) return window.location.replace(FAILED);
            // An older session of this browser is over: nothing of it stays, here or in another tab (FD10, AB16).
            queries.clear();
            createTabSync(TAB_APP, "", () => {}).ended();
            window.location.replace(`/login/${step.next}`);
        } catch {
            window.location.replace(FAILED);
        }
    });

    return <SwitchWait icon={Building2} />;
}
