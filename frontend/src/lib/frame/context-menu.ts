/**
 * Suppresses the browser's default context menu unless running in debug mode
 * or an earlier handler has already prevented the event.
 *
 * Returns `true` when `preventDefault()` was invoked, otherwise `false`.
 */
export function suppressDefaultContextMenu(
  event: Pick<Event, "defaultPrevented" | "preventDefault">,
  isDebug: boolean,
): boolean {
  // Evaluate isDebug per event rather than caching at module load because Wails
  // injects `window._wails.environment` asynchronously after startup.
  if (isDebug || event.defaultPrevented) {
    return false;
  }

  // Intentionally avoid stopping propagation so future component-level custom
  // context menus can still inspect or claim events before they reach `window`.
  event.preventDefault();
  return true;
}
