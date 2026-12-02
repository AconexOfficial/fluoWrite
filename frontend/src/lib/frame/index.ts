export { default as LeftSidebar } from "./LeftSidebar.svelte";
export { default as MainFrame } from "./MainFrame.svelte";
export { default as MainStage } from "./MainStage.svelte";
export { default as RightSidebar } from "./RightSidebar.svelte";
export { default as StatusBar } from "./StatusBar.svelte";
export { default as TitleBar } from "./TitleBar.svelte";

export { suppressDefaultContextMenu } from "./context-menu";
export {
  createFrameLayout,
  type FrameLayoutController,
  type FrameLayoutOptions,
} from "./layout.svelte";
export {
  BUILTIN_THEMES,
  createThemeController,
  type MediaQueryLike,
  type ThemeController,
  type ThemeControllerOptions,
} from "./theme.svelte";
export {
  createFullscreenController,
  handleFullscreenKeydown,
  isFullscreenShortcut,
  type FullscreenController,
  type FullscreenKeyEvent,
  type FullscreenKeyOptions,
  type FullscreenSubscriber,
} from "./fullscreen.svelte";
export {
  createWailsWindowBridge,
  subscribeWindowFullscreen,
  subscribeWindowMaximised,
} from "./window-bridge";
export {
  FRAME_BREAKPOINTS,
  FRAME_DEFAULTS,
  FRAME_ELEMENT_IDS,
  FRAME_STORAGE_KEYS,
  type ActivityRailItem,
  type FrameLayoutSnapshot,
  type RgbaColor,
  type StorageLike,
  type ThemeAppearance,
  type ThemeDefinition,
  type ThemePreference,
  type WindowControlsBridge,
} from "./types";
