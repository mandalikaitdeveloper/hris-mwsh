import { zodResolver } from "@hookform/resolvers/zod";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { FormSheet } from "@hris/ui/form-sheet";
import { offlineIcon } from "@hris/ui/offline-icon";
import { Skeleton } from "@hris/ui/skeleton";
import { SubmitButton } from "@hris/ui/submit-button";
import { TextField } from "@hris/ui/text-field";
import { group } from "@hris/web-core/active-context";
import { errorText, isUncertain } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { SUBMIT_TEXT, UI_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Layers, RotateCcw, RotateCw, X } from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "@hris/ui/toaster";
import { useUnsaved } from "#/components/layout/use-unsaved";
import { changeGroupProfileFn } from "../company.functions";
import { SETUP_TEXT } from "../company.labels";
import { companyQueries } from "../company.queries";
import { type GroupNameForm, groupNameForm } from "../company.schema";
import type { GroupProfile } from "../company.server";
import { useRefreshCompanies } from "./use-refresh-companies";

const SHEET = { title: "Nama Grup", icon: Layers, description: SETUP_TEXT.nameScope };
const LABELS = { name: "Nama" };
const toValues = ({ name }: GroupProfile): GroupNameForm => ({ name: name ?? "" });

/** The summary of the start page has no version, so the sheet reads the name itself. */
export function GroupNameSheet({ onClose }: { onClose: () => void }) {
    const profile = useQuery({ ...companyQueries.groupProfile(), staleTime: 0 });
    const [opened, setOpened] = useState<GroupProfile>();
    // The form starts with a fresh answer, not with one of an earlier visit.
    if (!opened && profile.data && !profile.isFetching) setOpened(profile.data);
    if (opened) return <NameForm read={opened} onClose={onClose} />;
    return (
        <FormSheet
            {...SHEET}
            busy={false}
            onClose={onClose}
            onSubmit={(event) => event.preventDefault()}
            footer={
                <div className="flex justify-end">
                    <Button variant="outline" onClick={onClose}>
                        <X aria-hidden />
                        Batal
                    </Button>
                </div>
            }
        >
            {profile.error && !profile.isFetching ? (
                <Alert>
                    {errorText(profile.error)}
                    <Button variant="outline" onClick={() => void profile.refetch()}>
                        <RotateCw aria-hidden />
                        Coba Lagi
                    </Button>
                </Alert>
            ) : (
                <Skeleton className="h-16" />
            )}
        </FormSheet>
    );
}

function NameForm({ read, onClose }: { read: GroupProfile; onClose: () => void }) {
    const refresh = useRefreshCompanies(group);
    const [base, setBase] = useState(read);
    const watched = useQuery({ ...companyQueries.watchGroupProfile(), initialData: read });
    const newer = watched.data.version > base.version ? watched.data : undefined;
    const form = useForm<GroupNameForm>({
        resolver: zodResolver(groupNameForm),
        mode: "onTouched",
        defaultValues: toValues(base),
    });
    const unsaved = useUnsaved(form.formState.isDirty);
    const save = useMutation({
        mutationFn: ({ name }: GroupNameForm) =>
            changeGroupProfileFn({ data: { context: { kind: "group" }, body: { name, version: base.version } } }),
        onSuccess: () => {
            toast.success(SETUP_TEXT.nameSaved);
            onClose();
        },
        onError: (cause) => {
            if (!isUncertain(cause)) return applyFormError(form, cause);
            form.setError("root.server", { type: "no_connection", message: SETUP_TEXT.nameUncertain });
        },
        // Also after a failure: an old version or a lost answer shows as the banner (FD11).
        onSettled: refresh,
    });
    const state = useSubmitState({ form, mutation: save, schema: groupNameForm, labels: LABELS, edit: true });
    const close = () => unsaved.askFirst(onClose);
    const failed = form.formState.errors.root?.server;
    return (
        <>
            <FormSheet
                {...SHEET}
                busy={state.busy}
                onClose={close}
                onSubmit={form.handleSubmit((values) => save.mutateAsync(values).catch(() => {}))}
                footer={
                    <>
                        <FormAlert icon={offlineIcon(failed)}>{failed?.message}</FormAlert>
                        <SubmitButton
                            {...state}
                            texts={SUBMIT_TEXT}
                            secondary={
                                <Button variant="outline" disabled={state.busy} onClick={close}>
                                    <X aria-hidden />
                                    Batal
                                </Button>
                            }
                        >
                            Simpan
                        </SubmitButton>
                    </>
                }
            >
                {newer && (
                    <Alert tone="info">
                        {UI_TEXT.changedElsewhere}
                        <Button
                            variant="outline"
                            onClick={() =>
                                unsaved.askFirst(() => {
                                    setBase(newer);
                                    form.reset(toValues(newer));
                                })
                            }
                        >
                            <RotateCcw aria-hidden />
                            Muat Ulang
                        </Button>
                    </Alert>
                )}
                <TextField
                    control={form.control}
                    name="name"
                    label={LABELS.name}
                    autoComplete="off"
                    readOnly={state.busy}
                    required
                />
            </FormSheet>
            {unsaved.dialog}
        </>
    );
}
