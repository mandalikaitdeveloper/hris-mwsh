import { queryOptions } from "@tanstack/react-query";
import { mapStyleFn } from "./map.functions";

export const mapQueries = {
    /** A setting of the deployment, not data of a Company: the key holds no context (FA06). It changes with a restart. */
    style: () =>
        queryOptions({
            queryKey: ["map-style"],
            queryFn: ({ signal }) => mapStyleFn({ signal }),
            staleTime: Number.POSITIVE_INFINITY,
        }),
};
