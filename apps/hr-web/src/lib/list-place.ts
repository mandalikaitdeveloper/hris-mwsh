import type { Pager } from "@hris/ui/data-table";
import { z } from "zod";

/** The limits of the API (ADR 0028). */
const page = z.int().min(1).max(1000);
const limit = z.int().min(1).max(100);

/** The place in a numbered list, in the URL. A bad value falls back; it never breaks the page (FD04). */
export const addressPlace = { page: page.optional().catch(undefined), limit: limit.optional().catch(undefined) };
/** The same place in the input of a server function. */
export const queryPlace = { page, limit };

type Place = { page: number; limit: number };

export const toPlace = ({ page = 1, limit = 20 }: Partial<Place>): Place => ({ page, limit });

/** The first page has no `page` in the URL, so one page has one address. */
export const pagerOf = (place: Place, onSearch: (next: Partial<Place>) => void): Pager => ({
    ...place,
    onPage: (to) => onSearch({ page: to === 1 ? undefined : to }),
    onLimit: (rows) => onSearch({ limit: rows, page: undefined }),
});
