import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { errorText } from "@hris/web-core/app-error";
import { Download } from "lucide-react";
import { useDownload } from "./use-download";

type Props = { label: string; file: string; call: () => Promise<Response> };

export function DownloadButton({ label, file, call }: Props) {
    const download = useDownload(call, file);
    return (
        <div className="flex flex-col items-start gap-2">
            <Button variant="outline" disabled={download.busy} onClick={download.start}>
                <Download aria-hidden />
                {label}
            </Button>
            {download.error && <Alert>{errorText(download.error)}</Alert>}
        </div>
    );
}
