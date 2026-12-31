import { lazy } from "react";

// Loaded when they open, so the form library stays out of the lists (FA16). Each caller puts them into a `Suspense`.
export const DeleteDialog = lazy(() => import("./delete-dialog").then((part) => ({ default: part.DeleteDialog })));
export const DivisionSheet = lazy(() => import("./division-sheet").then((part) => ({ default: part.DivisionSheet })));
export const NameSheet = lazy(() => import("./name-sheet").then((part) => ({ default: part.NameSheet })));
export const RoleSheet = lazy(() => import("./role-sheet").then((part) => ({ default: part.RoleSheet })));
