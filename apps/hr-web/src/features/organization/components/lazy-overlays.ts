import { lazy } from "react";

// Loaded when they open, so the form library stays out of the lists (FA16). Each caller puts them into a `Suspense`.
export const DeleteDialog = lazy(() => import("./delete-dialog").then((part) => ({ default: part.DeleteDialog })));
export const DivisionSheet = lazy(() => import("./division-sheet").then((part) => ({ default: part.DivisionSheet })));
export const GroupRoleRightsDialog = lazy(() =>
    import("./rights-dialog").then((part) => ({ default: part.GroupRoleRightsDialog })),
);
export const GroupPanel = lazy(() => import("./group-panel").then((part) => ({ default: part.GroupPanel })));
export const NameSheet = lazy(() => import("./name-sheet").then((part) => ({ default: part.NameSheet })));
export const RoleRightsDialog = lazy(() =>
    import("./rights-dialog").then((part) => ({ default: part.RoleRightsDialog })),
);
export const RoleSheet = lazy(() => import("./role-sheet").then((part) => ({ default: part.RoleSheet })));
export const CompanyPanel = lazy(() => import("./company-panel").then((part) => ({ default: part.CompanyPanel })));
export const DivisionPanel = lazy(() => import("./division-panel").then((part) => ({ default: part.DivisionPanel })));
export const RolePanel = lazy(() => import("./role-panel").then((part) => ({ default: part.RolePanel })));
export const GroupDivisionSheet = lazy(() =>
    import("./group-division-sheet").then((part) => ({ default: part.GroupDivisionSheet })),
);
export const PositionsTab = lazy(() => import("./positions-tab").then((part) => ({ default: part.PositionsTab })));
