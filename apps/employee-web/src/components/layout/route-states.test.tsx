import { AppError } from "@hris/web-core/app-error";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ComponentProps } from "react";
import { expect, test, vi } from "vitest";
import { NotFoundPage, RouteError } from "./route-states";
import { BrandCard } from "./sign-in-card";

const invalidate = vi.fn();
// Only the router context is missing in a component test: everything else of the package stays real.
vi.mock("@tanstack/react-router", async (original) => ({
    ...(await original<typeof import("@tanstack/react-router")>()),
    useRouter: () => ({ invalidate }),
    getRouteApi: () => ({ useLoaderData: () => "HRIS Karyawan" }), // the brand of the root loader
    Link: ({ to, children, ...props }: ComponentProps<"a"> & { to: string }) => (
        <a href={to} {...props}>
            {children}
        </a>
    ),
}));

const failure = (status: number, code: string) =>
    new AppError({
        status,
        code,
        message: "Terjadi kendala di sistem. Coba lagi.",
        details: [],
        requestId: "abcdef12-9",
    });

test("a failed page shows the help code and repeats the loader with Coba Lagi (FS06, FU04)", async () => {
    render(<RouteError error={failure(500, "internal")} />);
    screen.getByRole("heading", { level: 1, name: "Halaman belum dapat dimuat" });
    expect(screen.getByRole("alert").textContent).toContain("Kode bantuan: ABCDEF12.");
    await userEvent.click(screen.getByRole("button", { name: "Coba Lagi" }));
    expect(invalidate).toHaveBeenCalledOnce();
});

test("a refused page offers no retry", () => {
    render(<RouteError error={failure(403, "permission_denied")} />);
    screen.getByRole("heading", { level: 1, name: "Anda tidak memiliki akses ke halaman ini" });
    expect(screen.queryByRole("button", { name: "Coba Lagi" })).toBeNull();
});

test("a defect shows no raw message", () => {
    render(<RouteError error={new Error("secret stack detail")} />);
    expect(screen.getByRole("alert").textContent).not.toContain("secret");
});

test.each([
    ["the error page", <RouteError key="error" error={failure(500, "internal")} />],
    ["the not-found page", <NotFoundPage key="missing" />],
])("%s is the centered card with the brand and one button", (_, page) => {
    render(page);
    expect(screen.getByRole("main").textContent).toContain("HRIS Karyawan");
    expect([...screen.queryAllByRole("button"), ...screen.queryAllByRole("link")]).toHaveLength(1);
});

test("a refused page has a way back", () => {
    render(<RouteError error={failure(403, "permission_denied")} />);
    expect(screen.getByRole("link", { name: "Ke Beranda" }).getAttribute("href")).toBe("/");
});

test("an error inside a card does not draw a second card", () => {
    render(
        <BrandCard>
            <RouteError error={failure(500, "internal")} />
        </BrandCard>,
    );
    expect(screen.getAllByRole("main")).toHaveLength(1);
    expect(screen.getAllByText("HRIS Karyawan")).toHaveLength(1);
});
