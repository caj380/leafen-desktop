import { api } from "@/api";
import { LeafenApiError } from "@/apiTransport";
import { activeProfileId } from "./profileRegistry";
import { fetchRuntimeConfig } from "./runtimeConfigService";
import { hasPublishedAddress, linkOrigin, serverOrigin, unreachedPublishedAddress } from "./serverOrigin";
import type { Session } from "@/types";

async function call(method: string, ...args: unknown[]): Promise<void> {
  const { Call } = await import("@wailsio/runtime");
  await Call.ByName(`main.LocalBrowser.${method}`, ...args);
}

/**
 * Where this computer's browser opens the window's server — this
 * computer's own or another one the app is signed in to: its outside
 * address, the one other devices open it at, whenever it has one that still
 * reaches it; else the address the window reaches it at.
 */
export async function browserOrigin(): Promise<string> {
  await fetchRuntimeConfig();
  return hasPublishedAddress() && !unreachedPublishedAddress() ? linkOrigin() : serverOrigin();
}

/**
 * How a page opens this once (desktop/local_browser.go): "app" in a window
 * of its own, "browser" in the browser, "" the way the person chose
 * (pagesWindow); the choice stays as it was.
 */
export type OpenOnce = "" | "app" | "browser";

/**
 * Opens a page of the window's server in this computer's browser, signed
 * in: at browserOrigin, on the page of a one-time device code the window
 * makes there, which signs that browser in as a device of the window's
 * account (desktop/local_browser.go) and goes on at `path`; a browser
 * already signed in to this account goes straight there, and the code ends
 * unused (components/auth/ownDeviceLink.ts). A code the browser wasn't
 * opened for is ended at once. Where the server's rules make no device code
 * for the account, the page opens at its own sign-in. The app marks the
 * address with its mark for this computer on that server (the window's
 * profile), so that browser leaves the menu bar's notices to the app.
 */
export async function openInBrowserSignedIn(session: Session, path: string, once: OpenOnce = ""): Promise<void> {
  const origin = await browserOrigin();
  let made: { id: string; code: string } | null = null;
  try {
    made = await api.createDeviceCode(session);
  } catch (caught) {
    if (!(caught instanceof LeafenApiError) || caught.status !== 403) throw caught;
    await call("OpenPageAt", activeProfileId(), origin, path, once);
    return;
  }
  try {
    await call("OpenDevicePageAt", activeProfileId(), origin, made.code, path, once);
  } catch (caught) {
    void api.cancelDeviceCode(session, made.id).catch(() => undefined);
    throw caught;
  }
}

/**
 * Where the window's server's pages start in the browser: the entrance it
 * names (lib/pagesEntrance.ts), past its service chooser at the root; a
 * server of a version before the chooser names none and starts its pages at
 * its root, which a company's server the app is signed in to may still be.
 */
export async function serverPagesPath(): Promise<string> {
  const { config } = await fetchRuntimeConfig();
  return config.pagesEntrance || "/";
}

/** Opens a page of the window's server in this computer's browser at browserOrigin, as signed in there already. */
export async function openInBrowserAt(path: string): Promise<void> {
  await call("OpenPageAt", activeProfileId(), await browserOrigin(), path, "");
}

/**
 * How the app opens the window's server's pages (desktop/page_window.go):
 * whether the person chose a window of their own for them (asApp), and how
 * one opens here for this server — the app a Chromium browser installed
 * from its pages ("installed"), that browser's app window ("window"), or
 * the browser itself where no browser here makes one ("browser": a Mac with
 * Safari alone, whose File › Add to Dock makes one).
 */
export type PagesWindowState = { asApp: boolean; way: "installed" | "window" | "browser" };

async function pagesWindowCall(method: string, ...args: unknown[]): Promise<PagesWindowState> {
  const { Call } = await import("@wailsio/runtime");
  return await Call.ByName(`main.LocalBrowser.${method}`, ...args) as PagesWindowState;
}

/** How the window's server's pages open from the app now. */
export async function pagesWindow(): Promise<PagesWindowState> {
  return await pagesWindowCall("PagesWindow", await browserOrigin());
}

/** Keeps the person's choice of a window of their own for pages, and says how one opens now. */
export async function setPagesWindow(asApp: boolean): Promise<PagesWindowState> {
  return await pagesWindowCall("SetPagesWindow", asApp, await browserOrigin());
}
