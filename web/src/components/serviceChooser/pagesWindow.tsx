import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { SettingSwitch } from "@/components/admin/AdministratorSettingRows";
import { GlobeIcon } from "@/icons/leafen";
import { AppWindowIcon } from "@/icons/leafen/deviceIcons";
import { pagesWindow, setPagesWindow, type OpenOnce, type PagesWindowState } from "@/lib/desktopBrowserOpen";
import { joinSentences } from "@/lib/sentenceGap";
import { onWindowReturn } from "@/lib/windowReturn";
import css from "./ServiceChooser.module.css";

/**
 * The app's choice of a window of their own for the server's pages
 * (desktop/page_window.go), read as its window opens and again as it comes
 * back — an app installed from such a window since makes it open in that
 * app —, and kept as the person changes it in the app's preferences; the
 * start screen's corner on "페이지" opens them the other way once
 * (PagesOtherWayCorner). Only the app's window has one; a browser's
 * chooser opens its pages in place.
 */
export function usePagesWindow(inApp: boolean) {
  const [state, setState] = useState<PagesWindowState | null>(null);
  useEffect(() => {
    if (!inApp) return undefined;
    let current = true;
    const read = () => {
      void pagesWindow().then((read) => { if (current) setState(read); }, () => undefined);
    };
    read();
    const stop = onWindowReturn(read);
    return () => {
      current = false;
      stop();
    };
  }, [inApp]);
  // The choice shows at the press, and goes back if the app refuses it.
  const choose = useCallback(async (asApp: boolean) => {
    let before: PagesWindowState | null = null;
    setState((current) => {
      before = current;
      return current ? { ...current, asApp } : current;
    });
    try {
      const chosen = await setPagesWindow(asApp);
      setState(chosen);
      return chosen;
    } catch (caught) {
      setState(before);
      throw caught;
    }
  }, []);
  return { state, choose };
}

/**
 * What the "페이지" card's one line says once it opened its pages, by how they
 * opened: short words. A Mac with no browser to open them as an app opened
 * them in the browser, and says so; why, and what Safari offers, is told
 * beside the choice (the corner's title, the preferences' help).
 */
export function pagesOpenedKey(state: PagesWindowState | null): string {
  if (!state?.asApp) return "opened";
  return state.way === "installed" ? "openedInstalled" : state.way === "window" ? "openedWindow" : "opened";
}

/**
 * The corner of the "페이지" card: the pages the other way, this once — as
 * an app where they open in the browser, in the browser where the person
 * chose a window of their own — the choice kept as it was. Its words go
 * where the card is too narrow for them; its title and name keep them.
 */
export function PagesOtherWayCorner({ asApp, noAppBrowser, disabled, onOpen }: {
  asApp: boolean; noAppBrowser: boolean; disabled: boolean; onOpen(once: OpenOnce): void;
}) {
  const { t } = useTranslation("desktopLanding");
  const words = t(asApp ? "openInBrowser" : "openAsApp");
  const title = !asApp && noAppBrowser ? `${words}\n${t("pagesWindow.noAppBrowser")}` : words;
  return (
    <button type="button" className={css.corner} disabled={disabled} aria-label={words} title={title}
      onClick={() => onOpen(asApp ? "browser" : "app")} data-desktop-landing-pages-way={asApp ? "browser" : "app"}>
      {asApp ? <GlobeIcon size="tiny" aria-hidden="true" /> : <AppWindowIcon size="tiny" aria-hidden="true" />}
      <span className={css.cornerWords}>{words}</span>
    </button>
  );
}

/** The preferences' switch for the same choice. */
export function PagesWindowSetting({ state, onChange }: { state: PagesWindowState | null; onChange(asApp: boolean): void }) {
  const { t } = useTranslation("desktopLanding");
  if (!state) return null;
  return (
    <SettingSwitch title={t("pagesWindow.title")} on={state.asApp}
      description={joinSentences([t("pagesWindow.help"), state.way === "browser" && t("pagesWindow.noAppBrowser")])}
      onChange={onChange} data-desktop-pages-window={state.asApp ? "app" : "browser"} />
  );
}
