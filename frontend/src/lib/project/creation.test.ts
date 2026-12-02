import { describe, expect, it } from "vitest";
import { creationPointerAction, creationRequest, type CreationPointerAction } from "./creation";
import type { CreationDraft } from "./manuscript";

describe("creation requests", () => {
  it("adds a Group with an explicit display name and no legacy title", () => {
    const draft: CreationDraft = {
      kind: "group",
      address: [2],
      title: " Chapter ",
      anchor: [1],
      after: true,
    };

    expect(creationRequest(draft)).toEqual({
      kind: "add",
      request: {
        type: "group",
        displayName: " Chapter ",
        anchor: [1],
        after: true,
      },
    });
    expect(creationRequest(draft)).not.toHaveProperty("request.title");
  });

  it("adds a Text with an explicit blank display name", () => {
    expect(creationRequest({ kind: "text", address: [0], title: "" })).toEqual({
      kind: "add",
      request: { type: "markdown", displayName: "" },
    });
  });

  it("adds a Group with an explicit blank display name", () => {
    expect(creationRequest({ kind: "group", address: [0], title: "" })).toEqual({
      kind: "add",
      request: { type: "group", displayName: "" },
    });
  });

  it("keeps a typed Text display name independent of its filename", () => {
    expect(creationRequest({ kind: "text", address: [1], title: "Opening Scene" })).toEqual({
      kind: "add",
      request: { type: "markdown", displayName: "Opening Scene" },
    });
  });

  it("groups the captured selection with the required empty title", () => {
    expect(
      creationRequest({
        kind: "group",
        address: [1],
        title: "Wrapper",
        span: { address: [1], indices: [1, 2] },
        addresses: [[1], [2]],
      }),
    ).toEqual({
      kind: "group",
      request: {
        title: "",
        displayName: "Wrapper",
        addresses: [[1], [2]],
      },
    });
  });

  it("keeps a blank Group Selection name explicit", () => {
    expect(
      creationRequest({
        kind: "group",
        address: [1],
        title: "",
        span: { address: [1], indices: [1] },
        addresses: [[1]],
      }),
    ).toEqual({
      kind: "group",
      request: { title: "", displayName: "", addresses: [[1]] },
    });
  });
});

describe("creation pointer policy", () => {
  it.each<{
    inside: boolean;
    locked: boolean;
    invalid: boolean;
    expected: CreationPointerAction;
  }>([
    { inside: true, locked: false, invalid: false, expected: "ignore" },
    { inside: false, locked: true, invalid: false, expected: "ignore" },
    { inside: false, locked: false, invalid: true, expected: "ignore" },
    { inside: false, locked: false, invalid: false, expected: "submit" },
  ])(
    "returns $expected for inside=$inside locked=$locked invalid=$invalid",
    ({ inside, locked, invalid, expected }) => {
      expect(creationPointerAction(inside, locked, invalid)).toBe(expected);
    },
  );
});
