export interface NamingInteraction {
  readonly pointerPending: boolean;
  readonly activationDispatch: boolean;
  pointerSequence(outsideNaming: boolean): void;
  beginClick(isTrusted: boolean, detail: number): void;
  pointerCancel(): void;
  pointerBlocked(unresolved: boolean): boolean;
  activationBlocked(unresolved: boolean): boolean;
}

/**
 * Tracks two separate pieces of naming state:
 * - the live pointer sequence that began outside a naming field, and
 * - the activation dispatch for the pointer-generated click from that sequence.
 *
 * Keyboard activation never touches either flag; it is gated only by the
 * caller's unresolved-naming state. A sequence released without a click is
 * superseded by the next primary pointerdown or pointer cancellation.
 */
export function createNamingInteraction(): NamingInteraction {
  let pointerPending = $state(false);
  let activationDispatch = $state(false);
  let generation = 0;

  return {
    get pointerPending(): boolean {
      return pointerPending;
    },

    get activationDispatch(): boolean {
      return activationDispatch;
    },

    /** Records whether the current primary pointerdown was outside naming. */
    pointerSequence(outsideNaming: boolean): void {
      generation++;
      pointerPending = outsideNaming;
      activationDispatch = false;
    },

    /**
     * Marks the pointer-generated click that consumes the pending sequence.
     * Synthetic, assistive, or keyboard clicks have detail 0 and are ignored.
     */
    beginClick(isTrusted: boolean, detail: number): void {
      if (!pointerPending || !isTrusted || detail <= 0) return;
      generation++;
      pointerPending = false;
      activationDispatch = true;
      const current = generation;
      setTimeout(() => {
        if (generation === current) activationDispatch = false;
      }, 0);
    },

    /** Cancels a live pointer sequence without a click. */
    pointerCancel(): void {
      generation++;
      pointerPending = false;
      activationDispatch = false;
    },

    /** Pointerdown targets are blocked while naming is unresolved or its press is live. */
    pointerBlocked(unresolved: boolean): boolean {
      return unresolved || pointerPending;
    },

    /** Click actions are blocked while naming is unresolved or its pointer click dispatches. */
    activationBlocked(unresolved: boolean): boolean {
      return unresolved || activationDispatch;
    },
  };
}
