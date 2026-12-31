/** Apart from the dialog, because the header of a Company needs it before the dialog loads (FA16). */
import { group } from "@hris/web-core/active-context";
import { CirclePause, CirclePlay } from "lucide-react";
import { activateCompanyFn, deactivateCompanyFn } from "../company.functions";
import { ACTIVATION_REASONS, COMPANY_TEXT, DEACTIVATION_REASONS } from "../company.labels";
import { activationReason, deactivationReason } from "../company.schema";
import type { CompanyRecord } from "../company.server";

const options = (reasons: Record<string, string>) =>
    Object.entries(reasons).map(([value, label]) => ({ value, label }));

/** What each direction says and sends (BR5). */
const DEACTIVATE = {
    title: COMPANY_TEXT.deactivate,
    effect: COMPANY_TEXT.deactivateEffect,
    done: COMPANY_TEXT.deactivated,
    verb: "Nonaktifkan",
    icon: CirclePause,
    variant: "destructive",
    reasons: options(DEACTIVATION_REASONS),
    send: ({ id, version }: CompanyRecord, reason: string) =>
        deactivateCompanyFn({
            data: { context: group, id, body: { reason: deactivationReason.parse(reason), version } },
        }),
} as const;
const ACTIVATE = {
    title: COMPANY_TEXT.activate,
    effect: COMPANY_TEXT.activateEffect,
    done: COMPANY_TEXT.activated,
    verb: "Aktifkan",
    icon: CirclePlay,
    variant: "success",
    reasons: options(ACTIVATION_REASONS),
    send: ({ id, version }: CompanyRecord, reason: string) =>
        activateCompanyFn({ data: { context: group, id, body: { reason: activationReason.parse(reason), version } } }),
} as const;

export const statusAction = ({ status }: CompanyRecord) => (status === "active" ? DEACTIVATE : ACTIVATE);
