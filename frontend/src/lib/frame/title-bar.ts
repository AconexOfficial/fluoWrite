const interactiveSelector = "button, a, input, select, textarea, [role='button'], .wails-no-drag";

/**
 * Returns true when a title-bar double click should toggle maximization.
 * Interactive descendants keep their native behavior, and fullscreen must not
 * toggle the restored window state while the native transition is active.
 */
export function shouldToggleMaximiseOnDoubleClick(
  target: Element | null,
  fullscreen: boolean,
): boolean {
  if (fullscreen) {
    return false;
  }
  if (!target) {
    return true;
  }
  return target.closest(interactiveSelector) === null;
}
