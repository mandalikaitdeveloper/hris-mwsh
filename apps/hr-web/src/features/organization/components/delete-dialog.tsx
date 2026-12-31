import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { FormDialog } from "@hris/ui/form-dialog";
import { SubmitButton } from "@hris/ui/submit-button";
import { useMutation } from "@tanstack/react-query";
import { Trash2, X } from "lucide-react";
import { toast } from "@hris/ui/toaster";
import { ORGANIZATION_TEXT } from "../organization.labels";
import { type SaveTexts, saveErrorText } from "../save-error";

type Props = {
    /** The question. It names the object (DS-W04). */
    title: string;
    effect?: string;
    /** What a Group action changes (DS-HR05). */
    scope?: string;
    remove: () => Promise<unknown>;
    texts: SaveTexts & { removed: string };
    refresh: () => void;
    onClose: () => void;
    onDeleted: () => void;
};

const BUTTON = { busy: "Menghapus...", empty: "", wrong: "", unchanged: "" };

/** Asks before a delete (FF08, DS-O06). It stays open until the answer, so a refusal shows where the person looks. */
export function DeleteDialog(props: Props) {
    const { title, effect = ORGANIZATION_TEXT.irreversible, scope, remove, texts, refresh, onClose, onDeleted } = props;
    const deletion = useMutation({
        mutationFn: remove,
        onSuccess: () => {
            toast.success(texts.removed);
            onDeleted();
            onClose();
        },
        onSettled: refresh,
    });
    const { isPending: busy, isSuccess } = deletion;
    return (
        <FormDialog
            title={title}
            icon={Trash2}
            description={scope ? `${scope} ${effect}` : effect}
            busy={busy}
            onClose={onClose}
            onSubmit={(event) => {
                event.preventDefault();
                if (!busy && !isSuccess) deletion.mutate();
            }}
            footer={
                <>
                    <FormAlert>{deletion.error && saveErrorText(deletion.error, texts)}</FormAlert>
                    <SubmitButton
                        blocked={busy || isSuccess}
                        busy={busy}
                        unchanged={false}
                        empty={[]}
                        wrong={[]}
                        texts={BUTTON}
                        icon={Trash2}
                        variant="destructive"
                        secondary={
                            <Button variant="outline" disabled={busy} onClick={onClose}>
                                <X aria-hidden />
                                Batal
                            </Button>
                        }
                    >
                        Hapus
                    </SubmitButton>
                </>
            }
        >
            {null}
        </FormDialog>
    );
}
