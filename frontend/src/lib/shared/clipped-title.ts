/** Adds a native tooltip only while the element's text is visually clipped. */
export function clippedTitle(
  node: HTMLElement,
  text: string,
): { update(text: string): void; destroy(): void } {
  let label = text;
  let active = true;

  const measure = (): void => {
    if (!active) return;
    const content = node.firstElementChild;
    const contentWidth =
      content instanceof HTMLElement ? content.getBoundingClientRect().width : node.scrollWidth;
    if (contentWidth > node.clientWidth + 1) {
      node.title = label;
    } else {
      node.removeAttribute("title");
    }
  };

  const observer = new ResizeObserver(measure);
  observer.observe(node);
  measure();
  void document.fonts.ready.then(measure);

  return {
    update(next: string): void {
      label = next;
      measure();
    },
    destroy(): void {
      active = false;
      observer.disconnect();
      node.removeAttribute("title");
    },
  };
}
