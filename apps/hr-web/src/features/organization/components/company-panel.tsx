import { Button } from "@hris/ui/button";
import { group } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { Link } from "@tanstack/react-router";
import { Building2, Copy, FolderTree } from "lucide-react";
import { useRights } from "#/components/layout/use-rights";
import { PANEL_TEXT } from "../chart.labels";
import { PanelSheet } from "./panel-sheet";

type Props = {
    companyId: string;
    name: string;
    /** Undefined without the right. */
    onAdd: (() => void) | undefined;
    onClose: () => void;
};

/** The panel of a Company of the chart of the Group (L13). */
export function CompanyPanel({ companyId, name, onAdd, onClose }: Props) {
    const { rights } = useRights(group);
    return (
        <PanelSheet title={name} description={PANEL_TEXT.company} onClose={onClose}>
            <div className="flex flex-col items-start gap-2">
                {onAdd && (
                    <Button onClick={onAdd}>
                        <FolderTree aria-hidden />
                        {PANEL_TEXT.addDivision}
                    </Button>
                )}
                {rights && can(rights, "POST /hr/group/organization/copy/preview") && (
                    <Button asChild variant="outline">
                        <Link to="/group/organization/copy" search={{ company: companyId }}>
                            <Copy aria-hidden />
                            {PANEL_TEXT.copy}
                        </Link>
                    </Button>
                )}
                {rights && can(rights, "GET /hr/group/companies/{company_id}") && (
                    <Button asChild variant="outline">
                        <Link to="/group/companies/$companyId" params={{ companyId }}>
                            <Building2 aria-hidden />
                            {PANEL_TEXT.companyPage}
                        </Link>
                    </Button>
                )}
            </div>
        </PanelSheet>
    );
}
