import { Button } from "@hris/ui/button";
import { FormDialog } from "@hris/ui/form-dialog";
import { Link2, X } from "lucide-react";
import { CopyButton } from "#/features/session/components/copy-button";
import { PEOPLE_TEXT } from "../account.labels";
import type { AccessLink } from "../account.server";

export type ShownLink = AccessLink & { person: string };

/**
 * A value that shows once, so it is a dialog and no toast (DS-M02). The link opens the account of the person: keep it in
 * the state of the page that renders this, never in a query, an address, or a log. Closing the dialog drops it (FS14).
 */
export function AccessLinkDialog({ link, onClose }: { link: ShownLink; onClose: () => void }) {
    return (
        <FormDialog
            title={PEOPLE_TEXT.linkTitle(link.person)}
            icon={Link2}
            description={PEOPLE_TEXT.linkOnce[link.purpose]}
            busy={false}
            onClose={onClose}
            onSubmit={(event) => {
                event.preventDefault();
                onClose();
            }}
            footer={
                <div className="flex justify-end">
                    <Button variant="outline" onClick={onClose}>
                        <X aria-hidden />
                        Tutup
                    </Button>
                </div>
            }
        >
            <p className="rounded-md bg-muted p-3 text-body wrap-anywhere select-all">{link.url}</p>
            <div className="flex flex-wrap items-center gap-2">
                <CopyButton text={link.url} done={PEOPLE_TEXT.linkCopied} label="Salin Tautan" />
            </div>
        </FormDialog>
    );
}
