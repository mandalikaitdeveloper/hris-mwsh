import { closestCenter, DndContext, KeyboardSensor, PointerSensor, useSensor, useSensors } from "@dnd-kit/core";
import {
    SortableContext,
    sortableKeyboardCoordinates,
    useSortable,
    verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { GripVertical } from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "./button";

type Props = {
    /** The things in their order. The name is for a screen reader. */
    items: { id: string; name: string }[];
    /** The thing `id` was dropped on the place of `over`. */
    onMove: (id: string, over: string) => void;
    children: ReactNode;
};

/** A list that a person puts in order, by pointer and by keyboard. Its texts are Indonesian (DS-W06). */
export function Sortable({ items, onMove, children }: Props) {
    const sensors = useSensors(
        useSensor(PointerSensor),
        useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
    );
    const nameOf = (id: unknown) => items.find((item) => item.id === id)?.name ?? "";
    const rankOf = (id: unknown) => items.findIndex((item) => item.id === id) + 1;
    return (
        <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            onDragEnd={({ active, over }) => over && onMove(String(active.id), String(over.id))}
            accessibility={{
                screenReaderInstructions: {
                    draggable:
                        "Tekan spasi untuk mengangkat baris, pindahkan dengan panah, lalu tekan spasi lagi. Escape membatalkan.",
                },
                announcements: {
                    onDragStart: ({ active }) => `${nameOf(active.id)} diangkat.`,
                    onDragOver: ({ active, over }) =>
                        over ? `${nameOf(active.id)} di urutan ${rankOf(over.id)}.` : undefined,
                    onDragEnd: ({ active, over }) =>
                        over ? `${nameOf(active.id)} diletakkan di urutan ${rankOf(over.id)}.` : undefined,
                    onDragCancel: ({ active }) => `${nameOf(active.id)} kembali ke urutan semula.`,
                },
            }}
        >
            <SortableContext items={items.map(({ id }) => id)} strategy={verticalListSortingStrategy}>
                {children}
            </SortableContext>
        </DndContext>
    );
}

/** One thing of a `Sortable`. Spread `row` on its element, and put `handle` in it. */
export function useSortableItem({ id, name, disabled = false }: { id: string; name: string; disabled?: boolean }) {
    const { setNodeRef, setActivatorNodeRef, attributes, listeners, transform, transition, isDragging } = useSortable({
        id,
        disabled,
    });
    return {
        isDragging,
        row: {
            ref: setNodeRef,
            // Only while a drag moves it, so the server renders no style.
            style: transform ? { transform: `translate3d(0, ${transform.y}px, 0)`, transition } : undefined,
        },
        handle: disabled ? null : (
            <Button
                ref={setActivatorNodeRef}
                variant="ghost"
                size="icon"
                className="cursor-grab touch-none"
                {...attributes}
                {...listeners}
                aria-label={`Seret: ${name}`}
            >
                <GripVertical aria-hidden />
            </Button>
        ),
    };
}
