import { describe, expect, it } from "vitest";
import { findHoverPeerAtPoint, type MenuHoverPeerLike } from "../menu-hover-session.svelte";

interface TestPeer extends MenuHoverPeerLike {
  readonly name: string;
}

function peer(name: string, left: number, right: number): TestPeer {
  return {
    name,
    triggerEl: {
      getBoundingClientRect: () => ({
        left,
        top: 8,
        right,
        bottom: 32,
      }),
    },
  };
}

describe("findHoverPeerAtPoint", () => {
  it("hands Project to Settings and Settings to Project", () => {
    const project = peer("Project", 100, 180);
    const settings = peer("Settings", 200, 270);
    const peers = [project, settings];

    expect(findHoverPeerAtPoint({ x: 230, y: 20 }, peers, project)?.name).toBe("Settings");
    expect(findHoverPeerAtPoint({ x: 140, y: 20 }, peers, settings)?.name).toBe("Project");
  });

  it("skips the source trigger and ignores empty title-bar space", () => {
    const project = peer("Project", 100, 180);
    const settings = peer("Settings", 200, 270);
    const peers = [project, settings];

    expect(findHoverPeerAtPoint({ x: 140, y: 20 }, peers, project)).toBeNull();
    expect(findHoverPeerAtPoint({ x: 320, y: 20 }, peers, project)).toBeNull();
  });
});
