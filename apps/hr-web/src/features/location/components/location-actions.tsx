import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { FormDialog } from "@hris/ui/form-dialog";
import { SubmitButton } from "@hris/ui/submit-button";
import { toast } from "@hris/ui/toaster";
import { errorText } from "@hris/web-core/app-error";
import { SUBMIT_TEXT } from "@hris/web-core/messages";
import { can, type Rights } from "@hris/web-core/rights";
import { type UseMutationResult, useMutation } from "@tanstack/react-query";
import { CirclePause, CirclePlay, type LucideIcon, Trash2, X } from "lucide-react";
import { useState } from "react";
import { companyQueries } from "#/features/company/company.queries";
import { useRefresh } from "#/features/session/use-refresh";
import { LOCATION_ERRORS, LOCATION_TEXT } from "../location.labels";
import { locationCalls, operationsOf, type Place } from "../location.mode";
import { locationKeys } from "../location.queries";
import type { LocationRecord } from "../location.server";

export type LocationActionsProps = {
    place: Place;
    record: LocationRecord;
    rights: Rights;
    /** Runs `run` at once, or after "Buang perubahan?" when the form holds a draft (DS-O05). */
    askFirst: (run: () => void) => void;
    /** The answer of Nonaktifkan or Aktifkan. */
    onChanged: (record: LocationRecord) => void;
    /** The Location is gone, so the page closes. */
    onRemoved: () => void;
};

/** Nonaktifkan, Aktifkan, and Hapus. The API checks each right and version again (FS12, D12). */
export function LocationActions({ place, record, rights, askFirst, onChanged, onRemoved }: LocationActionsProps) {
    const refresh = useRefresh();
    const [dialog, setDialog] = useState<"deactivate" | "remove">();
    const calls = locationCalls(place);
    const operations = operationsOf(place);
    const version = { version: record.version };
    // Also after a failure: the record may be another one than this page shows (FD11).
    const readAgain = () => refresh(...locationKeys(place.companyId), companyQueries.setup().queryKey);
    const taken = (saved: LocationRecord, text: string) => {
        toast.success(text);
        onChanged(saved);
        setDialog(undefined);
    };
    const deactivate = useMutation({
        mutationFn: () => calls.deactivate(record.id, version),
        onSuccess: (saved) => taken(saved, LOCATION_TEXT.deactivated),
        onSettled: readAgain,
    });
    const activate = useMutation({
        mutationFn: () => calls.activate(record.id, version),
        onSuccess: (saved) => taken(saved, LOCATION_TEXT.activated),
        onSettled: readAgain,
    });
    const remove = useMutation({
        mutationFn: () => calls.remove(record.id, version),
        onSuccess: () => {
            toast.success(LOCATION_TEXT.removed);
            setDialog(undefined);
        },
        onSettled: readAgain,
    });
    // A dialog opens without the refusal of its last visit.
    const open = (next: "deactivate" | "remove") =>
        askFirst(() => {
            (next === "deactivate" ? deactivate : remove).reset();
            setDialog(next);
        });
    const mayWrite = can(rights, operations.write);
    const mayRemove = can(rights, operations.remove);
    if (!mayWrite && !mayRemove) return null;
    return (
        <div className="flex flex-col items-end gap-2">
            <div className="flex flex-wrap items-center gap-2">
                {mayWrite &&
                    (record.status === "active" ? (
                        <Button variant="outline" onClick={() => open("deactivate")}>
                            <CirclePause aria-hidden />
                            Nonaktifkan
                        </Button>
                    ) : (
                        <Button variant="success" disabled={activate.isPending} onClick={() => activate.mutate()}>
                            <CirclePlay aria-hidden />
                            Aktifkan
                        </Button>
                    ))}
                {mayRemove && (
                    <Button variant="destructive" onClick={() => open("remove")}>
                        <Trash2 aria-hidden />
                        Hapus
                    </Button>
                )}
            </div>
            <FormAlert>{activate.error && errorText(activate.error, LOCATION_ERRORS)}</FormAlert>
            {dialog === "deactivate" && (
                <ConfirmDialog
                    title={LOCATION_TEXT.deactivate(record.name)}
                    effect={LOCATION_TEXT.deactivateEffect}
                    icon={CirclePause}
                    verb="Nonaktifkan"
                    texts={SUBMIT_TEXT}
                    action={deactivate}
                    onClose={() => setDialog(undefined)}
                />
            )}
            {dialog === "remove" && (
                <ConfirmDialog
                    title={LOCATION_TEXT.remove(record.name)}
                    effect={LOCATION_TEXT.removeEffect}
                    icon={Trash2}
                    verb="Hapus"
                    texts={REMOVE_TEXTS}
                    // A callback of one call is skipped after the page closed, so a late answer moves nobody (DS-O05).
                    action={{ ...remove, mutate: () => remove.mutate(undefined, { onSuccess: () => onRemoved() }) }}
                    onClose={() => setDialog(undefined)}
                />
            )}
        </div>
    );
}

type ConfirmProps = {
    title: string;
    effect: string;
    icon: LucideIcon;
    verb: string;
    texts: typeof SUBMIT_TEXT | typeof REMOVE_TEXTS;
    action: Pick<UseMutationResult<unknown, Error, void>, "mutate" | "isPending" | "isSuccess" | "error">;
    onClose: () => void;
};

const REMOVE_TEXTS = { ...SUBMIT_TEXT, busy: "Menghapus..." };

/** Asks first (DS-O06). It stays open until the answer, so a refusal shows where the person looks. */
function ConfirmDialog({ title, effect, icon, verb, texts, action, onClose }: ConfirmProps) {
    const { mutate, isPending: busy, isSuccess, error } = action;
    return (
        <FormDialog
            title={title}
            icon={icon}
            description={effect}
            busy={busy}
            onClose={onClose}
            onSubmit={(event) => {
                event.preventDefault();
                if (!busy && !isSuccess) mutate();
            }}
            footer={
                <>
                    <FormAlert>{error && errorText(error, LOCATION_ERRORS)}</FormAlert>
                    <SubmitButton
                        blocked={busy || isSuccess}
                        busy={busy}
                        unchanged={false}
                        empty={[]}
                        wrong={[]}
                        texts={texts}
                        icon={icon}
                        variant="destructive"
                        secondary={
                            <Button variant="outline" disabled={busy} onClick={onClose}>
                                <X aria-hidden />
                                Batal
                            </Button>
                        }
                    >
                        {verb}
                    </SubmitButton>
                </>
            }
        >
            {null}
        </FormDialog>
    );
}
