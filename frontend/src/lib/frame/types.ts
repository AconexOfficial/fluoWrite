import type { Component } from "svelte";

/**
 * Versioned localStorage keys for persisting frame shell preferences.
 */
export const FRAME_STORAGE_KEYS = {
  layout: "fluowrite.frame.layout.v1",
  theme: "fluowrite.frame.theme.v1",
} as const;

/**
 * Default pixel dimensions for frame layout regions.
 */
export const FRAME_DEFAULTS = {
  leftSidebarWidth: 248,
  rightSidebarWidth: 280,
  minSidebarWidth: 180,
  maxSidebarWidth: 420,
  railWidth: 48,
  sidebarHeaderHeight: 44,
  titleBarHeight: 40,
  statusBarHeight: 28,
} as const;

/**
 * Stable DOM ids shared by frame elements and their ARIA relationships.
 */
export const FRAME_ELEMENT_IDS = {
  leftSidebar: "fluowrite-frame-left-sidebar",
} as const;

/**
 * Viewport width thresholds (CSS px) that automatically collapse sidebars.
 */
export const FRAME_BREAKPOINTS = {
  collapseRightBelow: 1024,
  collapseLeftBelow: 768,
} as const;

/**
 * Navigation item rendered inside the persistent far-left Activity Rail.
 */
export interface ActivityRailItem {
  id: string;
  label: string;
  icon: Component<{ class?: string }>;
}

/**
 * Serializable user preferences for the main frame layout.
 */
export interface FrameLayoutSnapshot {
  leftSidebarOpen: boolean;
  rightSidebarOpen: boolean;
  activeRailId: string;
  leftSidebarWidth: number;
  rightSidebarWidth: number;
}

/**
 * RGBA color tuple (0-255 channels) passed to Wails native window styling.
 */
export interface RgbaColor {
  r: number;
  g: number;
  b: number;
  a: number;
}

/**
 * Base polarity used for OS color-scheme sync and Tailwind dark variant.
 */
export type ThemeAppearance = "light" | "dark";

/**
 * Stored theme preference: "system" follows OS preference, otherwise a registered theme ID.
 */
export type ThemePreference = "system" | (string & {});

/**
 * Extensible theme definition for built-in and future custom themes.
 */
export interface ThemeDefinition {
  id: string;
  label: string;
  appearance: ThemeAppearance;
  windowBackground: RgbaColor;
  tokens?: Readonly<Record<string, string>>;
}

/**
 * Minimal storage contract so layout and theme state remain testable without DOM globals.
 */
export interface StorageLike {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
}

/**
 * Host window control contract abstracting Wails runtime APIs.
 */
export interface WindowControlsBridge {
  minimise(): Promise<void>;
  toggleMaximise(): Promise<void>;
  isMaximised(): Promise<boolean>;
  toggleFullscreen(): Promise<void>;
  /** Resolves native fullscreen state, or null when the query is unavailable. */
  isFullscreen(): Promise<boolean | null>;
  close(): Promise<void>;
  setBackgroundColour(r: number, g: number, b: number, a: number): Promise<void>;
  isMac(): boolean;
  /** Reports whether the app is running in Wails debug mode. */
  isDebug(): boolean;
}
