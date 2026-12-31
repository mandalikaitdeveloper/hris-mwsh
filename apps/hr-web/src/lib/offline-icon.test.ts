import { AppError, webError } from "@hris/web-core/app-error";
import { WifiOff } from "lucide-react";
import { expect, test } from "vitest";
import { offlineIcon } from "./offline-icon";

test("a lost network has its own icon, every other failure keeps the icon of the tone (DS-N06)", () => {
    expect(offlineIcon(webError(0, "no_connection"))).toBe(WifiOff);
    expect(offlineIcon(new AppError({ status: 500, code: "internal", message: "", details: [], requestId: "" }))).toBe(
        undefined,
    );
});
