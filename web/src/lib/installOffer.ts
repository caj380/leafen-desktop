import { isPackagedClient } from "./packagedClient";

// A window of its own the desktop app opened the server's pages in — a
// Chromium browser's app window, one page with no tabs or address bar
// (desktop/page_window.go) — offers to install the server's pages as an
// app: installed, they get their own icon in the Dock or the taskbar, and
// the desktop app opens them in that app from then on. The browser says
// the pages can be installed (its beforeinstallprompt) only where they
// aren't yet; the offer waits for it and goes with its answer. Answered or
// closed, it isn't made again in that window — a sign-in's reload makes it
// again until then. Only in a window of its own, never in a browser's tab
// or in the desktop app's own window, which draws no pages.

/** The event Chromium browsers send a page that can be installed. */
type InstallPrompt = Event & { prompt(): Promise<void> };

const OFFERED_KEY = "leafen:install-offer-made";
let waiting: InstallPrompt | null = null;
const listeners = new Set<() => void>();

function tell() {
  for (const listener of listeners) listener();
}

function offeredHere(): boolean {
  try {
    return sessionStorage.getItem(OFFERED_KEY) === "1";
  } catch {
    return false;
  }
}

/** Listens, from the start, for the browser saying this window's pages can be installed. */
export function watchInstallOffer(): void {
  if (typeof window === "undefined" || isPackagedClient()) return;
  window.addEventListener("beforeinstallprompt", (event) => {
    if (!window.matchMedia?.("(display-mode: standalone)").matches || offeredHere()) return;
    // The page offers it in its own words, once.
    event.preventDefault();
    waiting = event as InstallPrompt;
    tell();
  });
  window.addEventListener("appinstalled", () => {
    waiting = null;
    tell();
  });
}

export function followInstallOffer(listener: () => void): () => void {
  listeners.add(listener);
  return () => { listeners.delete(listener); };
}

/** Whether the offer stands now. */
export function installOffered(): boolean {
  return waiting !== null;
}

/** The offer is answered or closed: not again in this window. */
function installOfferMade(): void {
  try {
    sessionStorage.setItem(OFFERED_KEY, "1");
  } catch {
    // A window that keeps nothing may offer it again as it reloads.
  }
}

/** Asks the browser to install the pages, as the person pressed to. */
export async function acceptInstallOffer(): Promise<void> {
  const prompt = waiting;
  waiting = null;
  installOfferMade();
  tell();
  await prompt?.prompt();
}

/** The offer is closed unanswered: the browser keeps its own way to install. */
export function declineInstallOffer(): void {
  waiting = null;
  installOfferMade();
  tell();
}

/** The offer's words name the Mac's Dock or Windows' taskbar. */
export function installOfferOnWindows(): boolean {
  return /Windows/u.test(navigator.userAgent);
}
