import { queryOptions } from "@tanstack/react-query";
import { currentSessionFn } from "./session.functions";

export const sessionQueries = {
    current: () => queryOptions({ queryKey: ["session"], queryFn: ({ signal }) => currentSessionFn({ signal }) }),
};
