import type { ReactNode } from "react";
import { COMPANY_TEXT } from "#/features/company/company.labels";
import { chosenOf } from "../location.form";
import { LOCATION_KIND, LOCATION_TEXT, TIME_ZONE } from "../location.labels";
import type { LocationRecord } from "../location.server";
import { LocationActions } from "./location-actions";
import type { LocationFormProps } from "./location-form";
import { LocationCards } from "./location-form-cards";
import { LocationFrame, LocationScrollBox } from "./location-form-frame";
import { RegionLevels } from "./region-box";

type Props = LocationFormProps & {
    base: LocationRecord;
    onBase: (record: LocationRecord) => void;
    focusTitle: boolean;
};

const noDraft = (run: () => void) => run();
const noPoint = () => {};

/** For a person without the write right, and for everybody on an inactive Location: text, no field (DS-O03). */
export function LocationReader({ place, rights, base, onBase, focusTitle, map, back, onRemoved }: Props) {
    const region = chosenOf(base);
    const { point } = base;
    const differs = base.time_zone !== base.province_time_zone;
    return (
        <LocationFrame
            place={place}
            record={base}
            back={back}
            focusTitle={focusTitle}
            actions={
                <LocationActions
                    place={place}
                    record={base}
                    rights={rights}
                    askFirst={noDraft}
                    onChanged={onBase}
                    onRemoved={onRemoved}
                />
            }
        >
            <LocationScrollBox record={base}>
                <LocationCards
                    identity={
                        <dl className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
                            <Fact term="Kode">{base.code}</Fact>
                            <Fact term="Nama">{base.name}</Fact>
                            <Fact term={LOCATION_TEXT.kind}>{LOCATION_KIND[base.kind]}</Fact>
                        </dl>
                    }
                    address={
                        <dl className="grid gap-3 sm:grid-cols-2">
                            <Fact term="Alamat" wide>
                                {base.address}
                            </Fact>
                            <Fact term="Wilayah" wide>
                                {region && <RegionLevels chosen={region} />}
                            </Fact>
                            <Fact term="Kode Pos">{base.postal_code}</Fact>
                            <Fact term="Zona Waktu">
                                {TIME_ZONE[base.time_zone]}
                                {differs && (
                                    <span className="block text-help text-warning">
                                        {LOCATION_TEXT.zoneDiffers(TIME_ZONE[base.province_time_zone])}
                                    </span>
                                )}
                            </Fact>
                        </dl>
                    }
                    point={
                        <>
                            {map?.({
                                point: point && { latitude: point.latitude, longitude: point.longitude },
                                radius: point?.radius_m ?? null,
                                readOnly: true,
                                onPoint: noPoint,
                            })}
                            <dl className="grid gap-3 @sm:grid-cols-3">
                                <Fact term="Latitude">{point?.latitude.toFixed(6)}</Fact>
                                <Fact term="Longitude">{point?.longitude.toFixed(6)}</Fact>
                                {point && <Fact term="Radius (meter)">{point.radius_m}</Fact>}
                            </dl>
                        </>
                    }
                    contact={
                        <dl>
                            <Fact term="Telepon">{base.phone}</Fact>
                        </dl>
                    }
                />
            </LocationScrollBox>
        </LocationFrame>
    );
}

function Fact({ term, wide, children }: { term: string; wide?: boolean; children: ReactNode }) {
    return (
        <div className={wide ? "flex min-w-0 flex-col gap-1 sm:col-span-2" : "flex min-w-0 flex-col gap-1"}>
            <dt className="field-label">{term}</dt>
            <dd className="text-body wrap-anywhere whitespace-pre-line text-foreground">
                {children || COMPANY_TEXT.notFilled}
            </dd>
        </div>
    );
}
