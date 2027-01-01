import { AppError } from "@hris/web-core/app-error";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ComponentProps } from "react";
import { expect, test, vi } from "vitest";
import { NotFoundPage, RouteError } from "./route-states";

const invalidate = vi.fn();
// Only the router context is missing in a component test: everything else of the package stays real.
vi.mock("@tanstack/react-router", async (original) => ({
    ...(await original<typeof import("@tanstack/react-router")>()),
    useRouter: () => ({ invalidate }),
    Link: ({ children, ...props }: ComponentProps<"a">) => (
        <a href="/" {...props}>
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

test("outside the shell the page stands in the brand frame", () => {
    render(<RouteError error={failure(500, "internal")} />);
    expect(screen.getByRole("main").querySelector("h1")).toBeNull();
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
});

test("in its own frame the one action is large and as wide as its text", () => {
    render(<NotFoundPage />);
    const link = screen.getByRole("link", { name: "Ke Beranda" });
    expect(link.className).toContain("min-h-(--control-touch)");
    expect(link.className).toContain("self-start");
});
