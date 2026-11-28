export type SaveDecision = "save" | "discard" | "cancel";

export async function confirmTransition(
  dirty: boolean,
  ask: () => Promise<SaveDecision>,
  save: () => Promise<void>,
): Promise<boolean> {
  if (!dirty) return true;
  const decision = await ask();
  if (decision === "save") await save();
  return decision !== "cancel";
}
