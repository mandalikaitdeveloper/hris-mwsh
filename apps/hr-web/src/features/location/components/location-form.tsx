import { can, type Rights } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { useState } from "react";
import type { Point } from "../location.form";
import { operationsOf, type Place } from "../location.mode";
import { locationQueries } from "../location.queries";
import type { LocationRecord } from "../location.server";
import { LocationEditor } from "./location-form-editor";
import { LocationReader } from "./location-form-reader";

/** What the map of the page gets. The form works without one (BR13). */
export type MapSlot = {
    point: Point | null;
    /** In meters. Null without a point, and for a text that is no radius. */
    radius: number | null;
    readOnly: boolean;
    onPoint: (point: Point) => void;
};

export type LocationFormProps = {
    place: Place;
    /** The newest record that the page read. None for a new Location. */
    record?: LocationRecord;
    /** The rights of the context. Without the write right the values are text. */
    rights: Rights;
    map?: (slot: MapSlot) => ReactNode;
    /** The link back to the list, above the title. */
    back?: ReactNode;
    /** The answer of Tambah or Simpan. After Tambah the page opens the record. */
    onSaved: (record: LocationRecord) => void;
    /** The Location is gone, so the page closes. */
    onRemoved: () => void;
};

/** The object page of a Location: new, change, and read (DS-F03). The route guards the read right. */
export function LocationForm(props: LocationFormProps) {
    const { place, record } = props;
    // Another record starts with fresh values.
    return <LocationObject key={`${place.mode}:${place.companyId}:${record?.id ?? "new"}`} {...props} />;
}

const newest = (first?: LocationRecord, second?: LocationRecord) =>
    second && (!first || second.version > first.version) ? second : first;

function LocationObject(props: LocationFormProps) {
    const { place, record, rights } = props;
    /** The record that the page shows. A draft keeps it until the person takes a newer one (DS-M09). */
    const [base, setBase] = useState(record);
    /** The form and the text are two pages, so a status change leaves no button to return to (DS-A07). */
    const [moved, setMoved] = useState(false);
    const takeOver = (next: LocationRecord) => {
        if (next.status !== base?.status) setMoved(true);
        setBase(next);
    };
    const editing = can(rights, operationsOf(place).write) && base?.status !== "inactive";
    const watched = useQuery({
        ...locationQueries.watch(place, record?.id ?? ""),
        enabled: editing && record !== undefined,
        initialData: record, // the page read it just now
    });
    const latest = newest(record, watched.data);
    const newer = base && latest && latest.version > base.version ? latest : undefined;
    // Only a form can hold a draft. A text takes the newest record by itself (FD11).
    if (newer && !editing) setBase(newer);

    const shared = { ...props, onBase: takeOver, focusTitle: moved };
    if (editing) return <LocationEditor {...shared} base={base} newer={newer} />;
    return base ? <LocationReader {...shared} base={base} /> : null;
}
