import { zodResolver } from "@hookform/resolvers/zod";
import { TextField } from "@hris/ui/text-field";
import type { LucideIcon } from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { NAME_ERRORS } from "../organization.labels";
import { type ChangedName, type NameForm, nameForm } from "../organization.schema";
import { EditSheet } from "./edit-sheet";

type Named = { id: string; name: string; version: number };
type Props = {
    title: string;
    icon: LucideIcon;
    scope?: string;
    /** The record to rename. Without it the sheet adds one. */
    record?: Named;
    /** The same record from the newest read. */
    latest?: Named;
    add: (body: NameForm) => Promise<unknown>;
    rename: (id: string, body: ChangedName) => Promise<unknown>;
    texts: { saved: string; uncertain: string };
    refresh: () => void;
    onClose: () => void;
};

const LABELS = { name: "Nama" };

/** A Position and a Group role have a name only, so they share this form. */
export function NameSheet(props: Props) {
    const { title, icon, scope, record, latest, add, rename, texts, refresh, onClose } = props;
    const [base, setBase] = useState(record);
    const form = useForm<NameForm>({
        resolver: zodResolver(nameForm),
        mode: "onTouched",
        defaultValues: { name: record?.name ?? "" },
    });
    const newer = base && latest && latest.version > base.version ? latest : undefined;
    return (
        <EditSheet
            title={title}
            icon={icon}
            scope={scope}
            form={form}
            schema={nameForm}
            labels={LABELS}
            edit={base !== undefined}
            send={(body) => (base ? rename(base.id, { ...body, version: base.version }) : add(body))}
            texts={{ ...texts, errors: NAME_ERRORS }}
            refresh={refresh}
            onReload={
                newer &&
                (() => {
                    setBase(newer);
                    form.reset({ name: newer.name });
                })
            }
            onClose={onClose}
        >
            {(busy) => (
                <TextField
                    control={form.control}
                    name="name"
                    label={LABELS.name}
                    autoComplete="off"
                    readOnly={busy}
                    required
                />
            )}
        </EditSheet>
    );
}
