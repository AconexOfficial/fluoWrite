import { Events, System, Window } from "@wailsio/runtime";
import type { WindowControlsBridge } from "./types";

const fullscreenEventNames = [
  Events.Types.Common.WindowFullscreen,
  Events.Types.Common.WindowUnFullscreen,
  Events.Types.Windows.WindowFullscreen,
  Events.Types.Windows.WindowUnFullscreen,
  Events.Types.Mac.WindowDidEnterFullScreen,
  Events.Types.Mac.WindowDidExitFullScreen,
] as const;

function safeWindowCall<T>(fn: () => Promise<T>, fallback: T): Promise<T> {
  try {
    return fn().catch(() => fallback);
  } catch {
    return Promise.resolve(fallback);
  }
}

function runningOnWindows(): boolean {
  try {
    return System.IsWindows();
  } catch {
    return false;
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
    toggleFullscreen: () => safeWindowCall(() => Window.ToggleFullscreen(), undefined),
    // A failed native query must stay distinguishable from a real "false" so
    // callers do not mistake an unavailable runtime for an exited fullscreen.
    isFullscreen: () => {
      try {
        return Window.IsFullscreen().catch(() => null);
      } catch {
        return Promise.resolve(null);
      }
    },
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
 * Subscribes to native fullscreen transitions and invokes {@link onChange}
 * whenever one is observed. Platform-specific names are included alongside the
 * common aliases so controls follow Windows, macOS (post-transition), and
 * Linux events. Returns a cleanup handle.
 */
export function subscribeWindowFullscreen(onChange: () => void): () => void {
  let active = true;
  const unsubscribers: (() => void)[] = [];

  for (const eventName of fullscreenEventNames) {
    try {
      unsubscribers.push(
        Events.On(eventName, () => {
          if (active) onChange();
        }),
      );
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

/**
 * Subscribes to Wails window maximize/restore/resize/fullscreen events and
 * invokes {@link onChange} whenever the maximized state changes. Returns a
 * cleanup handle.
 *
 * On Windows the webview's edge-resize handling is kept in step with the
 * authoritative native state. Fullscreen events also trigger a sync so that
 * resizing stays disabled for the whole fullscreen transition and only resumes
 * after the native query confirms fullscreen has exited.
 */
export function subscribeWindowMaximised(
  onChange: (maximised: boolean) => void,
  bridge: Pick<WindowControlsBridge, "isMaximised" | "isFullscreen">,
): () => void {
  let active = true;
  let request = 0;

  const sync = (): void => {
    const currentRequest = ++request;
    const windows = runningOnWindows();
    const queries: [Promise<boolean>, Promise<boolean | null>] = [
      bridge.isMaximised(),
      windows ? bridge.isFullscreen() : Promise.resolve(null),
    ];
    void Promise.all(queries)
      .then(([maximised, fullscreen]) => {
        if (!active || currentRequest !== request) {
          return;
        }
        if (windows && typeof fullscreen === "boolean") {
          // The public SetResizable also removes the native frame style needed
          // for drag-to-restore. Disable only the webview's edge handling, and
          // never re-enable it while fullscreen is confirmed or unknown. Wails
          // also refuses native resize messages while fullscreen, so this keeps
          // the affordance itself out of the fullscreen frame.
          const host = window as Window & {
            _wails?: { setResizable?: (resizable: boolean) => void };
          };
          host._wails?.setResizable?.(!maximised && !fullscreen);
        }
        onChange(maximised);
      })
      .catch(() => {
        // Keep the last confirmed control state when a native query fails.
      });
  };

  sync();

  const unsubscribers: (() => void)[] = [];
  const eventNames = [
    Events.Types.Common.WindowMaximise,
    Events.Types.Common.WindowUnMaximise,
    Events.Types.Common.WindowRestore,
    Events.Types.Common.WindowDidResize,
    ...fullscreenEventNames,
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
    request++;
    for (const unsubscribe of unsubscribers) {
      unsubscribe();
    }
  };
}
