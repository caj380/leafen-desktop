import { useEffect, useState } from "react";
import { desktopBackground, desktopBackgroundAvailable, type DesktopBackgroundState } from "@/lib/desktopBackground";
import { desktopNetworkProxy, type DesktopNetworkProxyState } from "@/lib/desktopNetworkProxy";
import { DesktopBackground } from "./DesktopBackground";
import { DesktopNetworkProxy } from "./DesktopNetworkProxy";

/**
 * The desktop app's own settings under 서버 계정 — 이 컴퓨터 and its network
 * proxy — read together and drawn together, below what the page already
 * shows: each drawn as its own read came moved the one below it down.
 * A part whose read failed is left out, as before.
 */
/** `held`: read now, drawn only once released (what comes above it may still come). */
export function ThisComputerSettings({ held = false }: { held?: boolean } = {}) {
  const shown = desktopBackgroundAvailable();
  const [read, setRead] = useState<ThisComputerRead | null>(null);
  useEffect(() => {
    if (!shown) return undefined;
    let live = true;
    void readThisComputerSettings().then((value) => { if (live) setRead(value); });
    return () => { live = false; };
  }, [shown]);
  if (!shown || !read || held) return null;
  return <ThisComputerRows read={read} />;
}

/** This computer's settings as read together; a part whose read failed is null. */
export type ThisComputerRead = { background: DesktopBackgroundState | null; proxy: DesktopNetworkProxyState | null };

/** Reads this computer's settings together, for a screen that draws them with its other parts. */
export async function readThisComputerSettings(): Promise<ThisComputerRead> {
  const [background, proxy] = await Promise.allSettled([desktopBackground.state(), desktopNetworkProxy.state()]);
  return {
    background: background.status === "fulfilled" ? background.value : null,
    proxy: proxy.status === "fulfilled" ? proxy.value : null,
  };
}

/** This computer's settings as read, a part whose read failed left out. */
export function ThisComputerRows({ read }: { read: ThisComputerRead }) {
  return (
    <>
      <DesktopBackground initial={read.background} />
      <DesktopNetworkProxy initial={read.proxy} />
    </>
  );
}
