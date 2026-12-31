import { getRouteApi } from "@tanstack/react-router";

const root = getRouteApi("__root__");

/** `APP_NAME` of the deployment. The root loader can be the part that failed: then there is no name. */
export function useAppName() {
    return root.useLoaderData({ select: (data) => data?.name }) ?? "";
}
