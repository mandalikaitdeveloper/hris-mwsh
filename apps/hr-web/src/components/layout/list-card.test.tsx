import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ListCard } from "./list-card";

const follows = (first: Node, second: Node) =>
    Boolean(first.compareDocumentPosition(second) & Node.DOCUMENT_POSITION_FOLLOWING);

describe("ListCard (DS-F07)", () => {
    it("puts the filters, a line, and the content in this order", () => {
        render(
            <ListCard filters={<input aria-label="Cari" />}>
                <p>Tabel</p>
            </ListCard>,
        );
        const line = screen.getByRole("separator");
        expect(follows(screen.getByRole("textbox", { name: "Cari" }), line)).toBe(true);
        expect(follows(line, screen.getByText("Tabel"))).toBe(true);
    });

    it("has no filter panel and no line without filters", () => {
        render(
            <ListCard>
                <p>Tabel</p>
            </ListCard>,
        );
        expect(screen.queryByRole("separator")).toBeNull();
        screen.getByText("Tabel");
    });
});
