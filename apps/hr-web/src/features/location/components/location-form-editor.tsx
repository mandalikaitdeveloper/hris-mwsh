import { zodResolver } from "@hookform/resolvers/zod";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { RadioGroupField } from "@hris/ui/radio-group-field";
import { SubmitButton } from "@hris/ui/submit-button";
import { TextField } from "@hris/ui/text-field";
import { TextareaField } from "@hris/ui/textarea-field";
import { toast } from "@hris/ui/toaster";
import { isUncertain } from "@hris/web-core/app-error";
import { SUBMIT_TEXT, UI_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Plus, RotateCcw, Save, X } from "lucide-react";
import { useId, useState } from "react";
import { type Control, useController, useForm, useWatch } from "react-hook-form";
import type { z } from "zod";
import { useUnsaved } from "#/components/layout/use-unsaved";
import { companyQueries } from "#/features/company/company.queries";
import { useRefresh } from "#/features/session/use-refresh";
import { applyLocationError, type ChosenRegion, chosenOf, type Point, pointOf, radiusOf } from "../location.form";
import { LOCATION_KIND, LOCATION_TEXT, TIME_ZONE } from "../location.labels";
import { locationCalls, locationsLink } from "../location.mode";
import { locationKeys } from "../location.queries";
import { fieldsOf, type LocationFields, locationForm } from "../location.schema";
import type { LocationRecord, PlaceAt, Region } from "../location.server";
import { AddressSuggestion } from "./address-suggestion";
import { CurrentPosition } from "./current-position";
import { LocationActions } from "./location-actions";
import type { LocationFormProps } from "./location-form";
import { LocationCards } from "./location-form-cards";
import { LocationFrame, LocationScrollBox } from "./location-form-frame";
import { LocationPointFields } from "./location-form-point";
import { PlaceSearch } from "./place-search";
import { RegionBox } from "./region-box";
import { keyOf, useAddressSuggestion } from "./use-address-suggestion";

type Values = z.output<typeof locationForm>;

type Props = LocationFormProps & {
    /** The record that the form opened with. Its version goes with each save (FD11). None for a new Location. */
    base: LocationRecord | undefined;
    /** A newer version from elsewhere. The draft stays until the person takes it (DS-M09). */
    newer: LocationRecord | undefined;
    onBase: (record: LocationRecord) => void;
    focusTitle: boolean;
};

const options = (labels: Record<string, string>) => Object.entries(labels).map(([value, label]) => ({ value, label }));

const POINT_LABELS: Record<string, string> = {
    latitude: "Latitude",
    longitude: "Longitude",
    radius_m: "Radius (meter)",
};

/** In the order of the form. The line above the button names the failing part of the point. */
function labelsOf(point: LocationFields["point"]): Record<keyof LocationFields, string> {
    const part = locationForm.shape.point.safeParse(point).error?.issues[0]?.path[0];
    return {
        code: "Kode",
        name: "Nama",
        kind: LOCATION_TEXT.kind,
        address: "Alamat",
        district_code: "Wilayah",
        village_code: LOCATION_TEXT.village,
        postal_code: "Kode Pos",
        time_zone: "Zona Waktu",
        phone: "Telepon",
        point: POINT_LABELS[String(part)] ?? "Latitude",
    };
}

export function LocationEditor(props: Props) {
    const { place, rights, base, newer, onBase, focusTitle, map, back, onSaved, onRemoved } = props;
    const refresh = useRefresh();
    const form = useForm<LocationFields, unknown, Values>({
        resolver: zodResolver(locationForm),
        mode: "onTouched",
        defaultValues: fieldsOf(base),
    });
    // reason: a field component reads the values of the fields, not the output of the resolver
    const control = form.control as unknown as Control<LocationFields>;
    const unsaved = useUnsaved(form.formState.isDirty);
    const [address, district, village, timeZone, point] = useWatch({
        control,
        name: ["address", "district_code", "village_code", "time_zone", "point"],
    });
    /** The region that the person chose. The one of the record needs no copy. */
    const [picked, setPicked] = useState<ChosenRegion>();
    const ofRecord = base && district === base.district_code && village === (base.village_code ?? "");
    const region = ofRecord ? chosenOf(base) : (picked ?? null);

    const take = (record: LocationRecord) => {
        onBase(record);
        form.reset(fieldsOf(record));
    };
    const save = useMutation({
        mutationFn: (values: Values) => {
            const calls = locationCalls(place);
            return base ? calls.change(base.id, { ...values, version: base.version }) : calls.add(values);
        },
        onSuccess: (saved) => {
            toast.success(LOCATION_TEXT.saved);
            if (base) take(saved);
            else unsaved.done();
        },
        onError: (cause) => {
            // Tambah has no `Idempotency-Key`, so a lost answer is no failure (DS-M07, S11).
            if (base || !isUncertain(cause)) return applyLocationError(form, cause);
            form.setError("root.server", { type: "no_connection", message: LOCATION_TEXT.uncertain });
        },
        // Also after a failure: an old version, another status, or a lost answer shows at the next read (FD11).
        onSettled: () => refresh(...locationKeys(place.companyId), ...(base ? [] : [companyQueries.setup().queryKey])),
    });
    const labels = labelsOf(point);
    const state = useSubmitState({ form, mutation: save, schema: locationForm, labels, edit: base !== undefined });
    const failed = form.formState.errors.root?.server;

    const touch = { shouldDirty: true, shouldTouch: true } as const;
    const setPoint = ({ latitude, longitude }: Point) => {
        // A change that arrives while the request runs would be lost with the answer.
        if (state.busy) return;
        form.setValue("point.latitude", latitude.toFixed(6), touch);
        form.setValue("point.longitude", longitude.toFixed(6), touch);
        void form.trigger("point");
    };
    const clearPoint = () => {
        form.setValue("point", fieldsOf().point, { ...touch, shouldValidate: true });
        form.setFocus("point.latitude"); // the button goes away (DS-A07)
    };
    const districtField = useController({ control, name: "district_code" });
    const choose = (chosen: Region) => {
        setPicked({ ...chosen, province_time_zone: chosen.time_zone });
        const set = { ...touch, shouldValidate: true };
        form.setValue("district_code", chosen.district_code, set);
        form.setValue("village_code", chosen.village_code ?? "", set);
        // Each choice fills both again, also over a correction of the person.
        form.setValue("postal_code", chosen.postal_code ?? "", set);
        form.setValue("time_zone", chosen.time_zone, set);
    };

    const pointKey = keyOf(point);
    const suggestion = useAddressSuggestion(place, pointKey, state.busy);
    /** A found position sets the point, and then asks for its address. */
    const located = (position: Point) => {
        const { latitude, longitude } = form.getValues("point");
        setPoint(position);
        suggestion.ask(position, form.getValues("point"), { latitude, longitude }, () => {
            // Only the coordinates go back: the radius is a choice of the person.
            form.setValue("point.latitude", latitude, touch);
            form.setValue("point.longitude", longitude, touch);
            void form.trigger("point");
        });
    };
    /** Fills the form like a choice in the box Wilayah (AC31). */
    const takeAddress = ({ address, region: found }: PlaceAt) => {
        if (address) form.setValue("address", address, { ...touch, shouldValidate: true });
        if (found) choose(found);
        suggestion.drop();
        form.setFocus(address ? "address" : "district_code"); // the button goes away (DS-A07)
    };

    const shown = pointOf(point);
    const differs = region && timeZone && timeZone !== region.province_time_zone;
    const readOnly = state.busy;
    const shared = { control, readOnly, autoComplete: "off" };
    const codeHelpId = useId();
    return (
        <LocationFrame
            place={place}
            record={base}
            back={back}
            focusTitle={focusTitle}
            actions={
                base && (
                    <LocationActions
                        place={place}
                        record={base}
                        rights={rights}
                        // A status action and a delete leave this form, so a draft asks first (DS-O05).
                        askFirst={(run) =>
                            unsaved.askFirst(() => {
                                form.reset();
                                run();
                            })
                        }
                        onChanged={take}
                        onRemoved={onRemoved}
                    />
                )
            }
        >
            <form
                noValidate
                method="post" // a submit before the hydration must not put the values into the URL
                // A callback of one call is skipped after the page closed, so a late answer moves nobody (DS-O05).
                onSubmit={form.handleSubmit((values) =>
                    save.mutateAsync(values, { onSuccess: (saved) => onSaved(saved) }).catch(() => {}),
                )}
                className="flex min-h-0 flex-1 flex-col gap-4"
            >
                <LocationScrollBox record={base}>
                    {newer && (
                        <Alert tone="info">
                            {UI_TEXT.changedElsewhere}
                            <Button variant="outline" onClick={() => unsaved.askFirst(() => take(newer))}>
                                <RotateCcw aria-hidden />
                                Muat Ulang
                            </Button>
                        </Alert>
                    )}
                    <LocationCards
                        identity={
                            <>
                                {/* The help of Kode takes the width of both fields, so it stays on few lines. */}
                                <div className="flex flex-col gap-1">
                                    <div className="grid items-start gap-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
                                        <TextField
                                            {...shared}
                                            name="code"
                                            label="Kode"
                                            describedBy={codeHelpId}
                                            required
                                        />
                                        <TextField {...shared} name="name" label="Nama" required />
                                    </div>
                                    <p id={codeHelpId} className="text-help text-muted-foreground">
                                        {LOCATION_TEXT.codeHelp}
                                    </p>
                                </div>
                                <RadioGroupField
                                    control={control}
                                    name="kind"
                                    label={LOCATION_TEXT.kind}
                                    options={options(LOCATION_KIND)}
                                    disabled={readOnly}
                                    required
                                />
                            </>
                        }
                        address={
                            <>
                                <TextareaField
                                    {...shared}
                                    name="address"
                                    label="Alamat"
                                    help={LOCATION_TEXT.addressHelp}
                                    rows={2}
                                    required
                                />
                                <RegionBox
                                    place={place}
                                    chosen={region}
                                    onChoose={choose}
                                    error={districtField.fieldState.error?.message}
                                    inputRef={districtField.field.ref}
                                    onBlur={districtField.field.onBlur}
                                    disabled={readOnly}
                                />
                                <div className="grid items-start gap-3 sm:grid-cols-2">
                                    <TextField
                                        {...shared}
                                        name="postal_code"
                                        label="Kode Pos"
                                        help={LOCATION_TEXT.postalCodeHelp}
                                        inputMode="numeric"
                                    />
                                    <RadioGroupField
                                        control={control}
                                        name="time_zone"
                                        label="Zona Waktu"
                                        options={options(TIME_ZONE)}
                                        disabled={readOnly}
                                        required
                                        help={
                                            <>
                                                {LOCATION_TEXT.zoneHelp}
                                                {differs && (
                                                    <span className="block text-warning">
                                                        {LOCATION_TEXT.zoneDiffers(
                                                            TIME_ZONE[region.province_time_zone],
                                                        )}
                                                    </span>
                                                )}
                                            </>
                                        }
                                    />
                                </div>
                            </>
                        }
                        point={
                            <>
                                <PlaceSearch
                                    place={place}
                                    address={address}
                                    region={region}
                                    onPoint={setPoint}
                                    actions={
                                        <>
                                            <CurrentPosition
                                                pointKey={pointKey}
                                                saving={readOnly}
                                                onPress={suggestion.drop}
                                                onPoint={located}
                                            />
                                            <AddressSuggestion suggestion={suggestion.shown} onUse={takeAddress} />
                                        </>
                                    }
                                >
                                    {map?.({
                                        point: shown,
                                        radius: shown ? radiusOf(point.radius_m) : null,
                                        readOnly,
                                        onPoint: setPoint,
                                    })}
                                </PlaceSearch>
                                <LocationPointFields
                                    control={control}
                                    latitude={point.latitude}
                                    longitude={point.longitude}
                                    busy={readOnly}
                                    onClear={clearPoint}
                                />
                            </>
                        }
                        contact={
                            <TextField
                                {...shared}
                                name="phone"
                                label="Telepon (opsional)"
                                help={LOCATION_TEXT.phoneHelp}
                                type="tel"
                            />
                        }
                    />
                </LocationScrollBox>
                <div className="flex shrink-0 flex-col gap-2 border-t border-border pt-3">
                    <FormAlert icon={offlineIcon(failed)}>{failed?.message}</FormAlert>
                    {/* The line of DS-O04 stands at the left of the buttons. */}
                    <div className="*:flex-row *:flex-wrap *:items-center [&>div>div]:ml-auto [&>div>p]:min-w-48 [&>div>p]:flex-1">
                        <SubmitButton
                            {...state}
                            texts={SUBMIT_TEXT}
                            icon={base ? Save : Plus}
                            secondary={
                                <Button asChild variant="outline">
                                    <Link {...locationsLink(place)}>
                                        <X aria-hidden />
                                        Batal
                                    </Link>
                                </Button>
                            }
                        >
                            {base ? "Simpan" : "Tambah"}
                        </SubmitButton>
                    </div>
                </div>
            </form>
            {unsaved.dialog}
        </LocationFrame>
    );
}
