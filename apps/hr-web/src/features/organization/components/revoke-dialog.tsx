import { AlertDialog } from "@hris/ui/alert-dialog";
import { Button } from "@hris/ui/button";
import { ShieldX, X } from "lucide-react";
import { RIGHTS_TEXT } from "../rights.labels";

type Props = {
    open: boolean;
    name: string;
    people: number;
    /** What a Group action changes (DS-HR05). */
    scope: string | undefined;
    onClose: () => void;
    onConfirm: () => void;
};

/** Asks before the holders of a role lose a right (FF08, DS-O06). */
export function RevokeDialog({ open, name, people, scope, onClose, onConfirm }: Props) {
    const effect = RIGHTS_TEXT.revokeEffect(name);
    return (
        <AlertDialog
            open={open}
            onOpenChange={(next) => !next && onClose()}
            title={RIGHTS_TEXT.revoke(people)}
            icon={ShieldX}
            description={scope ? `${scope} ${effect}` : effect}
            secondary={
                <Button variant="outline">
                    <X aria-hidden />
                    Batal
                </Button>
            }
            primary={
                <Button variant="destructive" onClick={onConfirm}>
                    <ShieldX aria-hidden />
                    Cabut Hak Akses
                </Button>
            }
        />
    );
}
