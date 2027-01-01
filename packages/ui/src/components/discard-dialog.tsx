import { UI_TEXT } from "@hris/web-core/messages";
import { Trash2, X } from "lucide-react";
import { useRef } from "react";
import { AlertDialog } from "./alert-dialog";
import { Button } from "./button";

type Props = { open: boolean; onCancel: () => void; onDiscard: () => void };

/** Asks before unsaved work is lost (DS-O05). Exactly one of the two callbacks runs per answer. */
export function DiscardDialog({ open, onCancel, onDiscard }: Props) {
    // A press on "Buang" also closes the dialog, and a close alone means "Batal".
    const discarded = useRef(false);
    return (
        <AlertDialog
            open={open}
            onOpenChange={(next) => {
                if (!next && !discarded.current) onCancel();
                discarded.current = false;
            }}
            title={UI_TEXT.discard}
            icon={Trash2}
            description={UI_TEXT.discardEffect}
            secondary={
                <Button variant="outline">
                    <X aria-hidden />
                    Batal
                </Button>
            }
            primary={
                <Button
                    variant="destructive"
                    onClick={() => {
                        discarded.current = true;
                        onDiscard();
                    }}
                >
                    <Trash2 aria-hidden />
                    Buang
                </Button>
            }
        />
    );
}
