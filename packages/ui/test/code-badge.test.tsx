import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { CodeBadge } from "../src/components/code-badge";

it("shows the code as it is stored, with no uppercase by CSS", () => {
    render(<CodeBadge>Saw</CodeBadge>);
    expect(screen.getByText("Saw").className).not.toContain("uppercase");
});
