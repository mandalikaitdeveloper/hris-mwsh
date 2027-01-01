/** Test only: what the tests of the chart share. */
import { JABATAN, ROLE_RIGHTS } from "../fake-api";
import { type RoleRights, toModule } from "../organization.server";

export const OWN_RIGHTS: RoleRights = {
    id: JABATAN,
    name: "HR · Manager",
    is_system: false,
    is_own: false,
    modules: ROLE_RIGHTS.modules.map(toModule),
    keys: ROLE_RIGHTS.keys,
    people_count: 3,
    holders: ROLE_RIGHTS.holders,
    version: 5,
};

/** happy-dom lays nothing out, but its width decides what `matchMedia` answers. */
export function viewport(width: number) {
    // reason: the type of the DOM does not know the helper of happy-dom
    (window as unknown as { happyDOM: { setViewport: (size: { width: number }) => void } }).happyDOM.setViewport({
        width,
    });
}
