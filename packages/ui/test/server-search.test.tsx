import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { expect, it, vi } from "vitest";
import { ComboboxField } from "../src/components/combobox-field";
import { SearchChoice, type SearchOption } from "../src/components/search-choice";

const A = { value: "a", label: "PT A", hint: "PTA" };
const B = { value: "b", label: "PT B", hint: "PTB" };
const texts = {
    label: "Perusahaan",
    searchLabel: "Cari perusahaan",
    placeholder: "Pilih perusahaan",
    emptyText: "Perusahaan tidak ditemukan",
};

type Props = { options: SearchOption[]; onSearch?: (text: string) => void; busy?: boolean };

function Choice(props: Props) {
    const [value, setValue] = useState("");
    return <SearchChoice {...texts} {...props} value={value} onChange={setValue} />;
}

const trigger = (name: string) => screen.getByRole("button", { name });
const field = () => screen.getByRole("combobox", { name: "Cari perusahaan" });

it("names each text to its caller and shows the given options without a filter of its own", async () => {
    const user = userEvent.setup();
    const onSearch = vi.fn();
    render(<Choice options={[A, B]} onSearch={onSearch} />);
    await user.click(trigger("Perusahaan: Pilih perusahaan"));
    expect(onSearch).not.toHaveBeenCalled();
    await user.type(field(), "xy");
    expect(onSearch.mock.calls).toEqual([["x"], ["xy"]]);
    expect(screen.getAllByRole("option")).toHaveLength(2);
});

it("a choice keeps its label when the next answer does not hold it, and a close asks for the start again", async () => {
    const user = userEvent.setup();
    const onSearch = vi.fn();
    const view = render(<Choice options={[A, B]} onSearch={onSearch} />);
    await user.click(trigger("Perusahaan: Pilih perusahaan"));
    await user.type(field(), "b");
    await user.click(screen.getByRole("option", { name: /PT B/ }));
    expect(onSearch).toHaveBeenLastCalledWith("");
    view.rerender(<Choice options={[A]} onSearch={onSearch} />);
    trigger("Perusahaan: PT B");
});

it("a choice that goes away with a text ends its search, so the next one starts without it", async () => {
    const user = userEvent.setup();
    const onSearch = vi.fn();
    const view = render(<Choice key="first" options={[A, B]} onSearch={onSearch} />);
    await user.click(trigger("Perusahaan: Pilih perusahaan"));
    await user.type(field(), "b");
    // Back in the browser: the page of another record takes the place of this one.
    view.rerender(<Choice key="second" options={[A, B]} onSearch={onSearch} />);
    expect(onSearch.mock.calls).toEqual([["b"], [""]]);
    view.unmount();
    expect(onSearch).toHaveBeenCalledTimes(2);
});

it("one found option stays a choice, so the person can search again", () => {
    render(<Choice options={[A]} onSearch={() => {}} />);
    trigger("Perusahaan: Pilih perusahaan");
});

it("while it waits the list is busy and nothing says that no option exists", async () => {
    const user = userEvent.setup();
    const view = render(<Choice options={[]} onSearch={() => {}} busy />);
    await user.click(trigger("Perusahaan: Pilih perusahaan"));
    expect(screen.getByRole("listbox").getAttribute("aria-busy")).toBe("true");
    expect(screen.queryByText("Perusahaan tidak ditemukan")).toBeNull();
    view.rerender(<Choice options={[]} onSearch={() => {}} />);
    screen.getByText("Perusahaan tidak ditemukan");
});

it("Enter takes the last option when a shorter answer arrives", async () => {
    const user = userEvent.setup();
    const view = render(<Choice options={[A, B]} onSearch={() => {}} />);
    await user.click(trigger("Perusahaan: Pilih perusahaan"));
    await user.keyboard("{ArrowDown}");
    view.rerender(<Choice options={[A]} onSearch={() => {}} />);
    await user.keyboard("{Enter}");
    trigger("Perusahaan: PT A");
});

it("the form field passes the search on", async () => {
    const user = userEvent.setup();
    const onSearch = vi.fn();
    function Form() {
        const { control } = useForm({ defaultValues: { company: "" } });
        return <ComboboxField {...texts} control={control} name="company" options={[A]} onSearch={onSearch} />;
    }
    render(<Form />);
    await user.click(screen.getByRole("combobox", { name: "Perusahaan: Pilih perusahaan" }));
    await user.type(field(), "q");
    expect(onSearch).toHaveBeenCalledExactlyOnceWith("q");
    screen.getByRole("option", { name: /PT A/ });
});

it("a choice that a caller opens at once takes the search text first", () => {
    render(<SearchChoice {...texts} options={[A, B]} value="" onChange={() => {}} defaultOpen />);
    expect(document.activeElement).toBe(field());
});
