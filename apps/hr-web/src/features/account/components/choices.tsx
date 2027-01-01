/** The choices of the forms about a person. Each one asks its options operation, never the list of the module (S27). */
import { ComboboxField } from "@hris/ui/combobox-field";
import { Field, useFieldAria } from "@hris/ui/field";
import { SearchChoice } from "@hris/ui/search-choice";
import type { ActiveContext } from "@hris/web-core/active-context";
import type { Control, FieldPath, FieldValues } from "react-hook-form";
import { organizationQueries } from "#/features/organization/organization.queries";
import { accountQueries } from "../account.queries";
import { useChoiceSearch } from "./use-choice-search";

type Shared<T extends FieldValues> = {
    control: Control<T>;
    name: FieldPath<T>;
    disabled: boolean;
    /** The one that the person holds now. It is no choice. */
    current?: string;
};

type RoleProps<T extends FieldValues> = Shared<T> & { context: ActiveContext; companyId: string; label: string };

/** Give it the id of the Company as its key, so another Company starts without the search of this one. */
export function RoleField<T extends FieldValues>({ context, companyId, current = "", ...field }: RoleProps<T>) {
    const { failed, ...choice } = useChoiceSearch((q) => accountQueries.roleOptions(context, companyId, q), [current]);
    return (
        <ComboboxField
            {...field}
            {...choice}
            help={failed}
            searchLabel="Cari jabatan"
            placeholder="Pilih jabatan"
            emptyText="Jabatan tidak ditemukan"
            required
        />
    );
}

type GroupRoleProps<T extends FieldValues> = Shared<T> & {
    /** Offers "Tanpa Role Grup" first. */
    optional?: boolean;
};

export function GroupRoleField<T extends FieldValues>(props: GroupRoleProps<T>) {
    const { optional = false, current = "", ...field } = props;
    const { failed, options, ...choice } = useChoiceSearch(accountQueries.groupRoleOptions, [current]);
    return (
        <ComboboxField
            {...field}
            {...choice}
            options={optional ? [{ value: "", label: "Tanpa Role Grup" }, ...options] : options}
            label="Role Grup"
            help={failed}
            searchLabel="Cari role"
            placeholder="Pilih role"
            emptyText="Role tidak ditemukan"
            required={!optional}
        />
    );
}

type CompanyProps = {
    value: string;
    onChoose: (company: { id: string; name: string }) => void;
    leaveOut: readonly string[];
    error?: string;
    required?: boolean;
    disabled: boolean;
    placeholder?: string;
};

/** Not a field of a form by itself: a choice also changes what stands below it. */
export function CompanyChoice(props: CompanyProps) {
    const { value, onChoose, leaveOut, error, required, disabled, placeholder = "Pilih perusahaan" } = props;
    const { failed, ...choice } = useChoiceSearch(organizationQueries.companies, leaveOut);
    const aria = useFieldAria({ help: failed, error, required });
    return (
        <Field label="Perusahaan" aria={aria} help={failed} error={error}>
            <SearchChoice
                {...choice}
                label="Perusahaan"
                searchLabel="Cari perusahaan"
                placeholder={placeholder}
                emptyText="Perusahaan tidak ditemukan"
                value={value}
                onChange={(id) => {
                    const chosen = choice.options.find((option) => option.value === id);
                    if (chosen) onChoose({ id, name: chosen.label });
                }}
                trigger={{ ...aria, disabled }}
            />
        </Field>
    );
}
