import { describe, expect, it } from "vitest";
import { render } from "svelte/server";
import { FRAME_ELEMENT_IDS } from "../frame/types";
import ProjectTreeResizer from "./ProjectTreeResizer.svelte";
import { createProjectTreeWidth } from "./project-tree-width.svelte";

describe("ProjectTreeResizer", () => {
  it("renders a keyboard-operable separator with bounds and the sidebar target", () => {
    const controller = createProjectTreeWidth({ storage: null });
    controller.setActiveFolder("Lantern");

    const { body } = render(ProjectTreeResizer, {
      props: { controller, controlsId: FRAME_ELEMENT_IDS.leftSidebar },
    });

    expect(body).toContain('role="separator"');
    expect(body).toContain(`aria-controls="${FRAME_ELEMENT_IDS.leftSidebar}"`);
    expect(body).toContain('aria-orientation="vertical"');
    expect(body).toContain(`aria-valuemin="180"`);
    expect(body).toContain(`aria-valuemax="420"`);
    expect(body).toContain(`aria-valuenow="372"`);
    expect(body).toContain('tabindex="0"');
    expect(body).toContain("left-1/2 w-px -translate-x-1/2");
  });
});
