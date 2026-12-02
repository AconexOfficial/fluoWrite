/** Minimal pointer event used while guarding a dropdown trigger. */
export interface MenuTriggerPointerEvent {
  stopPropagation(): void;
}

/** Minimal keyboard event used while guarding a dropdown trigger. */
export interface MenuTriggerKeyboardEvent {
  readonly key: string;
  preventDefault(): void;
  stopPropagation(): void;
}

const activationKeys = new Set(["Enter", " ", "ArrowDown"]);

/**
 * Stops a blocked menu trigger's own pointerdown activation while leaving the
 * event available to window capture handlers and default focus behavior.
 */
export function guardMenuTriggerPointer(event: MenuTriggerPointerEvent, blocked: boolean): void {
  if (blocked) event.stopPropagation();
}

/** Stops a blocked synthetic or assistive click from opening the menu. */
export function guardMenuTriggerClick(event: MenuTriggerPointerEvent, blocked: boolean): void {
  if (blocked) event.stopPropagation();
}

/** Blocks keyboard activation of a menu trigger while naming owns the workspace. */
export function guardMenuTriggerKey(event: MenuTriggerKeyboardEvent, blocked: boolean): void {
  if (!blocked || !activationKeys.has(event.key)) return;
  event.preventDefault();
  event.stopPropagation();
}
