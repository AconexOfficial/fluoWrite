import { describe, expect, it } from "vitest";
import { isProjectNameConflict, projectNameKey, projectNameProblem } from "./project-name";

describe("project name validation", () => {
  it("matches occupied names according to the snapshot's case rules", () => {
    expect(projectNameKey("Harbor", true)).toBe(projectNameKey("harbor", true));
    expect(projectNameKey("Harbor", false)).not.toBe(projectNameKey("harbor", false));
  });

  it.each(["CON.txt", "CONOUT$", "LPT²"])("recognizes the reserved folder name %j", (name) => {
    expect(projectNameProblem(name)).toBe("reserved");
  });

  it("warns about a final period while allowing periods inside the name", () => {
    expect(projectNameProblem("Harbor.")).toBe("finalPeriod");
    expect(projectNameProblem("Vol. 2")).toBeUndefined();
  });

  it("checks length in UTF-8 bytes", () => {
    expect(projectNameProblem("é".repeat(127) + "a")).toBeUndefined();
    expect(projectNameProblem("é".repeat(128))).toBe("tooLong");
  });

  it("distinguishes a Wails destination collision from other failures", () => {
    expect(isProjectNameConflict(new Error("mkdir failed", { cause: { nameTaken: true } }))).toBe(
      true,
    );
    expect(isProjectNameConflict(new Error("project already exists"))).toBe(false);
    expect(isProjectNameConflict(new Error("mkdir failed", { cause: { nameTaken: false } }))).toBe(
      false,
    );
  });
});
