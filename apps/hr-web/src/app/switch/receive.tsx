import { UI_TEXT } from "@hris/web-core/messages";
import { createFileRoute } from "@tanstack/react-router";
import { SwitchReceive } from "#/features/session/components/switch-receive";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/switch/receive")({
    head: ({ matches }) => pageHead(UI_TEXT.switching, matches),
    component: SwitchReceive,
});
