import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { UI_TEXT } from "@hris/web-core/messages";
import { RotateCcw } from "lucide-react";

export function ChangedAlert({ onReload }: { onReload: () => void }) {
    return (
        <Alert tone="info">
            {UI_TEXT.changedElsewhere}
            <Button variant="outline" onClick={onReload}>
                <RotateCcw aria-hidden />
                Muat Ulang
            </Button>
        </Alert>
    );
}
