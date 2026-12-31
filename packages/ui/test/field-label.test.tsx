import { render, screen } from "@testing-library/react";
import { useForm } from "react-hook-form";
import { expect, it } from "vitest";
import { RadioGroupField } from "../src/components/radio-group-field";
import { TextField } from "../src/components/text-field";

function Form() {
    const { control } = useForm({ defaultValues: { name: "", level: "" } });
    return (
        <>
            <TextField control={control} name="name" label="Nama" required />
            <RadioGroupField control={control} name="level" label="Tingkat" options={[]} required />
        </>
    );
}

// The classes are the hooks that the stylesheet of an app restyles (DS-T09).
it("marks the label and the required star of each field for the app stylesheet", () => {
    render(<Form />);
    for (const text of ["Nama", "Tingkat"]) {
        const label = screen.getByText(text, { exact: false, selector: ".field-label" });
        expect(label.querySelector(".field-required")?.textContent).toBe(" *");
    }
});
