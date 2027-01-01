import { Copy } from "lucide-react";
import { Button } from "@hris/ui/button";
import { useState } from "react";
import { toast } from "@hris/ui/toaster";
import { FACTOR_TEXT } from "../second-factor.labels";

/** A refused clipboard is no success, so it says so beside the button and not in a toast (DS-M01). */
export function CopyButton({ text, done, label = "Salin" }: { text: string; done: string; label?: string }) {
    const [refused, setRefused] = useState(false);
    const copy = async () => {
        try {
            // Without HTTPS there is no `navigator.clipboard`: the same message.
            await navigator.clipboard.writeText(text);
            setRefused(false);
            toast.success(done);
        } catch {
            setRefused(true);
        }
    };
    return (
        <>
            <Button variant="outline" size="sm" onClick={() => void copy()}>
                <Copy aria-hidden />
                {label}
            </Button>
            <span role="status" className="text-help text-muted-foreground">
                {refused && FACTOR_TEXT.copyRefused}
            </span>
        </>
    );
}
