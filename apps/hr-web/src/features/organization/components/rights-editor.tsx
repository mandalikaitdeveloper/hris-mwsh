import { zodResolver } from "@hookform/resolvers/zod";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { LargeDialog } from "@hris/ui/large-dialog";
import { offlineIcon } from "@hris/ui/offline-icon";
import { SearchChoice } from "@hris/ui/search-choice";
import { SelectField } from "@hris/ui/select-field";
import { SubmitButton } from "@hris/ui/submit-button";
import { toast } from "@hris/ui/toaster";
import { errorText } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { SUBMIT_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation } from "@tanstack/react-query";
import { ShieldCheck, X } from "lucide-react";
import { type ReactNode, useLayoutEffect, useRef, useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { useUnsaved } from "#/components/layout/use-unsaved";
import type { RoleRights } from "../organization.server";
import { copyRights, diffOf, heldRights, toRights } from "../rights";
import { COPY_FROM, REASON_OPTIONS, RIGHTS_TEXT } from "../rights.labels";
import { changeReason, type ReplaceKeysBody, type RightsForm, rightsForm } from "../rights.schema";
import { applySaveError } from "../save-error";
import { ChangedAlert } from "./changed-alert";
import { RevokeDialog } from "./revoke-dialog";
import { RightsFields } from "./rights-modules";

export type RightsSource = { id: string; name: string };

export type Copy = {
    kind: keyof typeof COPY_FROM;
    /** The other roles of the same kind. */
    sources: RightsSource[];
    /** Opens the choice with the dialog. */
    open?: boolean;
    load: (id: string) => Promise<RoleRights>;
};

type Props = {
    /** The record that the form opened with. Its version goes with each save (FD11). */
    base: RoleRights;
    newer: RoleRights | undefined;
    /** How many people hold the role now. It can change without a new version. */
    people: number;
    /** What a Group action changes (DS-HR05). */
    scope: string | undefined;
    copy: Copy;
    /** Below the modules: the holders of a Group role. */
    extra: ReactNode;
    onBase: (role: RoleRights) => void;
    /** Reads the role now, past every cache. A newer version also arrives as `newer`. */
    reread: () => Promise<RoleRights>;
    replace: (body: ReplaceKeysBody) => Promise<RoleRights>;
    refresh: () => void;
    onClose: () => void;
};

const LABELS = { rights: "Hak Akses", reason: "Alasan" };
const toValues = ({ modules, keys }: RoleRights): RightsForm => ({ rights: toRights(modules, keys), reason: "" });

/** The rights dialog of a role that this person may change (L10, L11). */
export function RightsEditor(props: Props) {
    const { base, newer, people, scope, copy, extra, onBase, reread, replace, refresh, onClose } = props;
    const form = useForm<RightsForm>({
        resolver: zodResolver(rightsForm),
        mode: "onTouched",
        defaultValues: toValues(base),
    });
    const unsaved = useUnsaved(form.formState.isDirty);
    /** What the last copy into the draft took, and what it left. */
    const [copied, setCopied] = useState<{ name: string; kept: string[] }>();
    const copying = useMutation({
        mutationFn: async (source: RightsSource) => ({ source, role: await copy.load(source.id) }),
        onMutate: () => setCopied(undefined),
        onSuccess: ({ source, role }) => {
            const draft = form.getValues("rights");
            const { rights, kept } = copyRights(base.modules, draft, role.keys);
            for (const [key, value] of Object.entries(rights))
                if (value !== draft[key]) form.setValue(`rights.${key}`, value, { shouldDirty: true });
            setCopied({ name: source.name, kept });
        },
    });
    const take = (role: RoleRights) => {
        onBase(role);
        form.reset(toValues(role));
        setCopied(undefined);
    };
    const choose = (id: string) => {
        const source = copy.sources.find((one) => one.id === id);
        if (source) copying.mutate(source);
    };
    const save = useMutation({
        mutationFn: ({ rights, reason }: RightsForm) =>
            replace({
                keys: heldRights(base.modules, rights),
                reason: changeReason.parse(reason),
                version: base.version,
            }),
        onSuccess: () => {
            toast.success(RIGHTS_TEXT.saved);
            // `onClose` can be a navigation, and the saved draft must not stop it.
            unsaved.done();
            onClose();
        },
        onError: (cause) => applySaveError(form, cause, RIGHTS_TEXT),
        // Also after a failure: an old version or a lost answer shows as the banner (FD11).
        onSettled: refresh,
    });
    const state = useSubmitState({ form, mutation: save, schema: rightsForm, labels: LABELS, edit: true });
    // A reason alone is no change, and without a change nothing is missing (DS-O04).
    const draft = useWatch({ control: form.control, name: "rights" });
    const { added, removed } = diffOf(base.modules, base.keys, draft);
    const changed = added + removed > 0;
    /** The number of holders that the open question names. */
    const [asked, setAsked] = useState<number>();
    const asking = asked !== undefined && !state.busy;
    // A browser drops the focus from a disabled button. It comes back before the dialog remembers its opener (DS-A07).
    const opener = useRef<Element | null>(null);
    useLayoutEffect(() => {
        if (asking && opener.current instanceof HTMLElement) opener.current.focus();
    }, [asking]);
    const send = (values: RightsForm) => save.mutateAsync(values).catch(() => {});
    /** The dialog can be a minute old, so somebody may hold the role by now (FF08). */
    const sendOrAsk = async (values: RightsForm) => {
        let now: RoleRights;
        try {
            now = await reread();
        } catch (cause) {
            return applyFormError(form, cause); // nothing was sent, so no answer is lost
        }
        if (now.version > base.version) return; // the banner shows (DS-M09)
        if (now.people_count === 0) return send(values);
        setAsked(now.people_count);
    };
    const close = () =>
        unsaved.askFirst(() => {
            unsaved.done();
            onClose();
        });
    const failed = form.formState.errors.root?.server;
    const words = COPY_FROM[copy.kind];
    const busy = state.busy;
    return (
        <>
            <LargeDialog
                title={RIGHTS_TEXT.title(base.name)}
                icon={ShieldCheck}
                description={[scope, people > 0 && RIGHTS_TEXT.reach(people)].filter(Boolean).join(" ") || undefined}
                busy={busy}
                onClose={close}
                onSubmit={(event) => {
                    opener.current = document.activeElement;
                    void form.handleSubmit(removed > 0 ? sendOrAsk : send)(event);
                }}
                footer={
                    // A low and wide window has one row: the change line, "Alasan", and the buttons.
                    <div className="flex flex-col gap-4 md:[@media(max-height:40rem)]:flex-row md:[@media(max-height:40rem)]:flex-wrap md:[@media(max-height:40rem)]:items-end md:[@media(max-height:40rem)]:gap-2">
                        <div className="flex flex-wrap items-center justify-between gap-2 text-body md:[@media(max-height:40rem)]:flex-col md:[@media(max-height:40rem)]:items-start">
                            <p className="font-bold">{changed ? RIGHTS_TEXT.unsaved : RIGHTS_TEXT.unchanged}</p>
                            <div className="flex gap-2 text-help font-bold">
                                {added > 0 && (
                                    <span className="rounded-sm border border-success px-2 py-0.5 text-success">
                                        {RIGHTS_TEXT.added(added)}
                                    </span>
                                )}
                                {removed > 0 && (
                                    <span className="rounded-sm border border-destructive px-2 py-0.5 text-destructive">
                                        {RIGHTS_TEXT.removed(removed)}
                                    </span>
                                )}
                            </div>
                        </div>
                        {failed && (
                            <div className="md:[@media(max-height:40rem)]:order-first md:[@media(max-height:40rem)]:basis-full">
                                <FormAlert icon={offlineIcon(failed)}>{failed.message}</FormAlert>
                            </div>
                        )}
                        <div className="flex flex-wrap items-end justify-between gap-4 md:[@media(max-height:40rem)]:flex-1">
                            <div className="w-full md:w-64">
                                <SelectField
                                    control={form.control}
                                    name="reason"
                                    label={LABELS.reason}
                                    placeholder="Pilih alasan"
                                    options={REASON_OPTIONS}
                                    disabled={busy}
                                    required
                                />
                            </div>
                            <SubmitButton
                                {...state}
                                blocked={state.blocked || !changed || copying.isPending}
                                empty={changed ? state.empty : []}
                                wrong={changed ? state.wrong : []}
                                texts={SUBMIT_TEXT}
                                secondary={
                                    <Button variant="outline" disabled={busy} onClick={close}>
                                        <X aria-hidden />
                                        Batal
                                    </Button>
                                }
                            >
                                Simpan Hak Akses
                            </SubmitButton>
                        </div>
                    </div>
                }
            >
                {newer && <ChangedAlert onReload={() => unsaved.askFirst(() => take(newer))} />}
                {copying.error && <Alert>{errorText(copying.error)}</Alert>}
                {copied && (
                    <Alert tone="info">
                        <span className="block">{RIGHTS_TEXT.copied(copied.name)}</span>
                        {copied.kept.length > 0 && <span className="block">{RIGHTS_TEXT.notCopied(copied.kept)}</span>}
                    </Alert>
                )}
                <RightsFields
                    modules={base.modules}
                    form={form}
                    busy={busy}
                    copy={
                        copy.sources.length > 0 && (
                            <SearchChoice
                                label={RIGHTS_TEXT.copySource}
                                placeholder={words.button}
                                searchLabel={words.search}
                                emptyText={words.empty}
                                value=""
                                onChange={choose}
                                options={copy.sources.map(({ id, name }) => ({ value: id, label: name }))}
                                defaultOpen={copy.open}
                                trigger={{ disabled: busy || copying.isPending }}
                                className="md:w-64"
                            />
                        )
                    }
                />
                {extra}
            </LargeDialog>
            {unsaved.dialog}
            <RevokeDialog
                open={asking}
                name={base.name}
                people={asked ?? 0}
                scope={scope}
                onClose={() => setAsked(undefined)}
                onConfirm={() => void form.handleSubmit(send)()}
            />
        </>
    );
}
