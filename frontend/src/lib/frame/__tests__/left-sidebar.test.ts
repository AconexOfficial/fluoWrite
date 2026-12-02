import { describe, expect, it } from "vitest";
import { createRawSnippet } from "svelte";
import { render } from "svelte/server";
import LeftSidebar from "../LeftSidebar.svelte";
import { FRAME_ELEMENT_IDS } from "../types";

const resizer = createRawSnippet(() => ({
  render: () => '<span data-test-resizer="true"></span>',
}));

function renderSidebar(): string {
  return render(LeftSidebar, {
    props: {
      open: true,
      widthPx: 372,
      activeRailId: "manuscript",
      onSelectRailItem: () => undefined,
      resizer,
    },
  }).body;
}

describe("LeftSidebar resizing", () => {
  it("keeps the rail and project width separate and targets the stable aside id", () => {
    const body = renderSidebar();

    expect(body).toContain(`id="${FRAME_ELEMENT_IDS.leftSidebar}"`);
    expect(body).toMatch(/<nav[^>]*style="width: 48px;"/);
    expect(body).toMatch(/<aside[^>]*style="width: 372px;"/);
    expect(body).toContain('data-test-resizer="true"');
  });

  it("centers an overlay hit target on the divider without taking layout width", () => {
    const body = renderSidebar();

    expect(body).toContain("absolute inset-y-0 left-full z-20 w-3 -translate-x-1/2");
  });
});
