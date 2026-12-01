import { Events, System, Window } from "@wailsio/runtime";
import type { WindowControlsBridge } from "./types";

function safeWindowCall<T>(fn: () => Promise<T>, fallback: T): Promise<T> {
  try {
    return fn().catch(() => fallback);
  } catch {
    return Promise.resolve(fallback);
  }
}

/**
 * Creates a {@link WindowControlsBridge} backed by the Wails v3 runtime,
 * degrading safely when invoked outside a Wails webview (e.g. unit tests).
 */
export function createWailsWindowBridge(): WindowControlsBridge {
  return {
    minimise: () => safeWindowCall(() => Window.Minimise(), undefined),
    toggleMaximise: () => safeWindowCall(() => Window.ToggleMaximise(), undefined),
    isMaximised: () => safeWindowCall(() => Window.IsMaximised(), false),
    close: () => safeWindowCall(() => Window.Close(), undefined),
    setBackgroundColour: (r, g, b, a) =>
      safeWindowCall(() => Window.SetBackgroundColour(r, g, b, a), undefined),
    isMac: (): boolean => {
      try {
        return System.IsMac();
      } catch {
        return false;
      }
    },
    isDebug: (): boolean => {
      try {
        return System.IsDebug();
      } catch {
        return false;
      }
    },
  };
}

/**
 * Subscribes to Wails window maximize/restore/resize events and invokes
 * {@link onChange} whenever the maximized state changes. Returns a cleanup handle.
 */
export function subscribeWindowMaximised(
  onChange: (maximised: boolean) => void,
  bridge: Pick<WindowControlsBridge, "isMaximised">,
): () => void {
  let active = true;
  let request = 0;

  const sync = (): void => {
    const currentRequest = ++request;
    void bridge.isMaximised().then((maximised) => {
      if (active && currentRequest === request) {
        if (System.IsWindows()) {
          // The public SetResizable also removes the native frame style needed
          // for drag-to-restore. Disable only the webview's edge handling.
          const host = window as Window & {
            _wails?: { setResizable?: (resizable: boolean) => void };
          };
          host._wails?.setResizable?.(!maximised);
        }
        onChange(maximised);
      }
    });
  };

  sync();

  const unsubscribers: (() => void)[] = [];
  const eventNames = [
    Events.Types.Common.WindowMaximise,
    Events.Types.Common.WindowUnMaximise,
    Events.Types.Common.WindowRestore,
    Events.Types.Common.WindowDidResize,
  ] as const;

  for (const eventName of eventNames) {
    try {
      unsubscribers.push(Events.On(eventName, sync));
    } catch {
      // Ignore subscription errors when running outside a Wails runtime host.
    }
  }

  return () => {
    active = false;
    for (const unsubscribe of unsubscribers) {
      unsubscribe();
    }
  };
}
