"use client";

import { useEffect, useMemo, useRef, useSyncExternalStore } from "react";
import { useTranslation } from "react-i18next";
import { ToastStack } from "@/components/ToastStack";
import { acceptInstallOffer, declineInstallOffer, followInstallOffer, installOffered, installOfferOnWindows } from "@/lib/installOffer";
import { appToastStack, useToastMessageShown } from "@/lib/productToast";
import type { ToastAction } from "@/lib/toastStackView";

const noServerSnapshot = () => false;

/**
 * The offer to install the server's pages as an app, in a window of its own
 * the desktop app opened them in (lib/installOffer.ts): one notice where
 * the app's notices show, with an 설치 button, until it is answered or
 * closed — through the app's own stack once the app is drawn, and in a
 * stack of its own before (the device code's sign-in that opened it). Its
 * × in the app's stack closes the offer as the own stack's does.
 */
export function InstallOffer() {
  const { t } = useTranslation("desktopLanding");
  const offered = useSyncExternalStore(followInstallOffer, installOffered, noServerSnapshot);
  const message = t("installOffer.title");
  const detail = t(installOfferOnWindows() ? "installOffer.detailWindows" : "installOffer.detailMac");
  const install = useMemo<ToastAction>(() => ({ label: t("installOffer.install"), icon: "none", autoDismissMs: null, dismissible: true,
    onClick: () => void acceptInstallOffer().catch(() => undefined) }), [t]);
  const stack = offered ? appToastStack() : null;
  const shown = useToastMessageShown(message);
  const wasShown = useRef(false);
  useEffect(() => {
    if (!stack) return;
    if (shown) wasShown.current = true;
    else if (wasShown.current) declineInstallOffer();
  }, [stack, shown]);
  useEffect(() => {
    if (!stack) return undefined;
    stack.notify(message, "default", install, "none", detail, undefined, true);
    return () => stack.dismissMessage(message);
  }, [stack, message, detail, install]);
  if (!offered || stack) return null;
  return <ToastStack toasts={[{ id: "install-offer", icon: "none", message, detail, action: install }]} dismissToast={declineInstallOffer} />;
}
