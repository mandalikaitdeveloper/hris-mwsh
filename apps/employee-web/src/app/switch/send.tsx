import { UI_TEXT } from "@hris/web-core/messages";
import { createFileRoute } from "@tanstack/react-router";
import { SwitchSend } from "#/features/session/components/switch-send";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/switch/send")({
    head: ({ matches }) => pageHead(UI_TEXT.switching, matches),
    component: SwitchSend,
});
