import { UI_TEXT } from "@hris/web-core/messages";
import type { ReactNode } from "react";
import { Alert } from "./alert";
import { Button } from "./button";
import { AlertDialog } from "./overlay";

const focus = (node: HTMLElement | null) => node?.focus(); // module scope: a new function would focus on each render

/** The message of a failed save, directly above the submit button. It takes the focus (DS-M01). */
export function FormAlert({ children }: { children?: ReactNode }) {
    if (!children) return null;
    return (
        <Alert ref={focus} tabIndex={-1}>
            {children}
        </Alert>
    );
}

type DiscardProps = { open: boolean; onCancel: () => void; onDiscard: () => void };

/** Asks before unsaved work is lost (DS-O05). */
export function DiscardDialog({ open, onCancel, onDiscard }: DiscardProps) {
    return (
        <AlertDialog open={open} onOpenChange={(next) => !next && onCancel()} title={UI_TEXT.discard}>
            <p className="text-sm">{UI_TEXT.discardEffect}</p>
            <div className="flex justify-end gap-2">
                <Button variant="outline" onClick={onCancel}>
                    Batal
                </Button>
                <Button variant="destructive" onClick={onDiscard}>
                    Buang
                </Button>
            </div>
        </AlertDialog>
    );
}
