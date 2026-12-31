import { UI_TEXT } from "@hris/web-core/messages";

/** The copy table of `ui.md`, word by word. */
export const SIGN_IN_TEXT = {
    title: "Masuk",
    alerts: { ended: UI_TEXT.sessionEnded, switch: UI_TEXT.switchFailed },
    forgotPasswordAsk: "Lupa kata sandi?",
    forgotPassword: UI_TEXT.forgotPassword,
} as const;
