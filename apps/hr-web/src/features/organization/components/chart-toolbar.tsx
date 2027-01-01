import { Button } from "@hris/ui/button";
import { FieldBox, fieldPadding } from "@hris/ui/field-box";
import { Input } from "@hris/ui/input";
import { ChevronsDownUp, ChevronsUpDown, FolderTree, Search } from "lucide-react";
import type { ReactNode } from "react";
import { CHART_TEXT, PANEL_TEXT } from "../chart.labels";

type Props = {
    /** The choice of the Company: Group mode only. */
    choice?: ReactNode;
    /** Without a Division there is nothing to search. */
    search?: { label: string; text: string; onChange: (text: string) => void };
    /** Undefined when no box can fold. */
    fold?: { all: boolean; run: () => void };
    /** Undefined without the right. */
    onAdd?: () => void;
};

/** The filter panel of the chart, with its one primary action (DS-B01). */
export function ChartToolbar({ choice, search, fold, onAdd }: Props) {
    return (
        <>
            <div className="flex flex-col gap-4 md:flex-row md:items-center">
                {choice}
                {search && (
                    <div className="md:w-80">
                        <FieldBox icon={Search}>
                            <Input
                                size="field"
                                aria-label={search.label}
                                placeholder={search.label}
                                autoComplete="off"
                                className={fieldPadding(true)}
                                value={search.text}
                                onChange={(event) => search.onChange(event.target.value)}
                            />
                        </FieldBox>
                    </div>
                )}
            </div>
            <div className="flex flex-wrap items-center gap-2">
                {fold && (
                    <Button variant="outline" onClick={fold.run}>
                        {fold.all ? <ChevronsUpDown aria-hidden /> : <ChevronsDownUp aria-hidden />}
                        {fold.all ? CHART_TEXT.openAll : CHART_TEXT.foldAll}
                    </Button>
                )}
                {onAdd && (
                    <Button onClick={onAdd}>
                        <FolderTree aria-hidden />
                        {PANEL_TEXT.addDivision}
                    </Button>
                )}
            </div>
        </>
    );
}
