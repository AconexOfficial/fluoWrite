import type {
  BlockCreation,
  BlockGrouping,
} from "../../../bindings/fluowrite/backend/internal/project/models";
import type { CreationDraft } from "./manuscript";

/** A ready-to-send request for one inline creation draft. */
export type CreationRequest =
  { kind: "add"; request: BlockCreation } | { kind: "group"; request: BlockGrouping };

/** What an outside pointer press should do to the active creation field. */
export type CreationPointerAction = "ignore" | "submit";

/**
 * Builds the request for an inline draft. DisplayName is always explicit so an
 * empty field stays a blank display name instead of falling back to a generated
 * Group name or the Text filename. Group Selection keeps the legacy Title empty.
 */
export function creationRequest(draft: CreationDraft): CreationRequest {
  if (draft.span) {
    return {
      kind: "group",
      request: {
        title: "",
        displayName: draft.title,
        addresses: (draft.addresses ?? []).map((address) => [...address]),
      },
    };
  }

  return {
    kind: "add",
    request: {
      type: draft.kind === "text" ? "markdown" : "group",
      displayName: draft.title,
      ...(draft.anchor ? { anchor: [...draft.anchor] } : {}),
      ...(draft.after ? { after: true } : {}),
    },
  };
}

/**
 * An outside press submits only when the field is idle and valid. Presses inside
 * the field, locked workspaces, and invalid drafts leave the current state alone.
 */
export function creationPointerAction(
  insideField: boolean,
  locked: boolean,
  invalid: boolean,
): CreationPointerAction {
  return insideField || locked || invalid ? "ignore" : "submit";
}
