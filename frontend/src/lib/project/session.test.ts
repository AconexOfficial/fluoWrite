import { describe, expect, it, vi } from "vitest";
import type { Manifest } from "../../../bindings/fluowrite/backend/internal/project/models";
import type { ProjectCloseResult } from "../../../bindings/fluowrite/backend/services/models";
import {
  ACTIVE_PROJECT_STORAGE_KEY,
  ProjectCloseUnconfirmedError,
  createRestoreCloseGuard,
  openAndActivateProject,
  readActiveProjectFolder,
  runApprovedQuit,
  runProjectClose,
  writeActiveProjectFolder,
  type ProjectSessionStorage,
} from "./session";

function createMemoryStorage(
  initial: Record<string, string> = {},
): ProjectSessionStorage & { data: Map<string, string> } {
  const data = new Map<string, string>(Object.entries(initial));
  return {
    data,
    getItem: (key) => data.get(key) ?? null,
    setItem: (key, value) => {
      data.set(key, value);
    },
    removeItem: (key) => {
      data.delete(key);
    },
  };
}

describe("active project persistence", () => {
  it("round-trips the project folder through the dedicated key", () => {
    const storage = createMemoryStorage();
    writeActiveProjectFolder("Lantern Test", storage);

    expect(storage.data.get(ACTIVE_PROJECT_STORAGE_KEY)).toBe("Lantern Test");
    expect(readActiveProjectFolder(storage)).toBe("Lantern Test");
  });

  it("removes the remembered folder when the workspace has no project", () => {
    const storage = createMemoryStorage({ [ACTIVE_PROJECT_STORAGE_KEY]: "Old Story" });
    writeActiveProjectFolder(undefined, storage);

    expect(storage.data.has(ACTIVE_PROJECT_STORAGE_KEY)).toBe(false);
    expect(readActiveProjectFolder(storage)).toBeUndefined();
  });

  it("treats blank saved values as no project", () => {
    const saved = createMemoryStorage({ [ACTIVE_PROJECT_STORAGE_KEY]: "   " });
    expect(readActiveProjectFolder(saved)).toBeUndefined();

    const cleared = createMemoryStorage({ [ACTIVE_PROJECT_STORAGE_KEY]: "Old Story" });
    writeActiveProjectFolder("  ", cleared);
    expect(cleared.data.has(ACTIVE_PROJECT_STORAGE_KEY)).toBe(false);
  });

  it("keeps startup and quit working when the WebView denies storage", () => {
    const denied: ProjectSessionStorage = {
      getItem: () => {
        throw new Error("storage denied");
      },
      setItem: () => {
        throw new Error("storage denied");
      },
      removeItem: () => {
        throw new Error("storage denied");
      },
    };

    expect(readActiveProjectFolder(denied)).toBeUndefined();
    expect(() => {
      writeActiveProjectFolder("Lantern Test", denied);
    }).not.toThrow();
    expect(readActiveProjectFolder(null)).toBeUndefined();
    expect(() => {
      writeActiveProjectFolder("Lantern Test", null);
    }).not.toThrow();
  });
});

describe("restore close guard", () => {
  it("defers a close request while restoring and replays it once restore settles", () => {
    const guard = createRestoreCloseGuard();
    expect(guard.shouldDeferClose()).toBe(false);

    guard.beginRestore();
    expect(guard.shouldDeferClose()).toBe(true);
    expect(guard.shouldDeferClose()).toBe(true);
    expect(guard.finishRestore()).toBe(true);
    expect(guard.finishRestore()).toBe(false);
  });

  it("does not replay a close when restore settles without a request", () => {
    const guard = createRestoreCloseGuard();
    guard.beginRestore();
    expect(guard.finishRestore()).toBe(false);
    expect(guard.shouldDeferClose()).toBe(false);
  });
});

describe("approved quit sequencing", () => {
  it("leaves the stored project and close approval untouched when quit is canceled", async () => {
    const rememberActiveProject = vi.fn();
    const confirmClose = vi.fn<() => Promise<void>>();
    const closeWindow = vi.fn<() => Promise<void>>();

    await runApprovedQuit({
      transition: () => Promise.resolve(false),
      rememberActiveProject,
      confirmClose,
      closeWindow,
    });

    expect(rememberActiveProject).not.toHaveBeenCalled();
    expect(confirmClose).not.toHaveBeenCalled();
    expect(closeWindow).not.toHaveBeenCalled();
  });

  it("does not remember or approve a failed-save quit, and retries cleanly", async () => {
    const transition = vi
      .fn<() => Promise<boolean>>()
      .mockRejectedValueOnce(new Error("Disk is full"))
      .mockResolvedValueOnce(true);
    const rememberActiveProject = vi.fn();
    const confirmClose = vi.fn<() => Promise<void>>().mockResolvedValue(undefined);
    const closeWindow = vi.fn<() => Promise<void>>().mockResolvedValue(undefined);
    const quit = (): Promise<void> =>
      runApprovedQuit({ transition, rememberActiveProject, confirmClose, closeWindow });

    await expect(quit()).rejects.toThrow("Disk is full");
    expect(rememberActiveProject).not.toHaveBeenCalled();
    expect(confirmClose).not.toHaveBeenCalled();
    expect(closeWindow).not.toHaveBeenCalled();

    await expect(quit()).resolves.toBeUndefined();
    expect(rememberActiveProject).toHaveBeenCalledTimes(1);
    expect(confirmClose).toHaveBeenCalledTimes(1);
    expect(closeWindow).toHaveBeenCalledTimes(1);
  });

  it("remembers the active project before native close approval", async () => {
    const calls: string[] = [];

    await runApprovedQuit({
      transition: () => {
        calls.push("transition");
        return Promise.resolve(true);
      },
      rememberActiveProject: () => {
        calls.push("remember");
      },
      confirmClose: () => {
        calls.push("confirm");
        return Promise.resolve();
      },
      closeWindow: () => {
        calls.push("close");
        return Promise.resolve();
      },
    });

    expect(calls).toEqual(["transition", "remember", "confirm", "close"]);
  });
});

describe("project close sequencing", () => {
  const completedClose = (warning = ""): Promise<ProjectCloseResult> =>
    Promise.resolve({ warning });

  it("does not close or reset the workspace when the transition is canceled", async () => {
    const close = vi.fn<() => Promise<ProjectCloseResult>>();
    const reset = vi.fn<(warning: string) => void>();

    await runProjectClose({ transition: () => Promise.resolve(false), close, reset });

    expect(close).not.toHaveBeenCalled();
    expect(reset).not.toHaveBeenCalled();
  });

  it("does not retry or wrap a transition save failure", async () => {
    const close = vi.fn<() => Promise<ProjectCloseResult>>();
    const reset = vi.fn<(warning: string) => void>();
    const saveFailure = new Error("Disk is full");

    await expect(
      runProjectClose({
        transition: () => Promise.reject(saveFailure),
        close,
        reset,
      }),
    ).rejects.toBe(saveFailure);

    expect(close).not.toHaveBeenCalled();
    expect(reset).not.toHaveBeenCalled();
  });

  it("retries once when the close response is lost after the backend committed", async () => {
    const close = vi
      .fn<() => Promise<ProjectCloseResult>>()
      .mockRejectedValueOnce(new Error("IPC response lost"))
      .mockResolvedValueOnce({ warning: "" });
    const reset = vi.fn<(warning: string) => void>();

    await runProjectClose({
      transition: () => Promise.resolve(true),
      close,
      reset,
    });

    expect(close).toHaveBeenCalledTimes(2);
    expect(reset).toHaveBeenCalledTimes(1);
    expect(reset).toHaveBeenCalledWith("");
  });

  it("reports an unconfirmed close only when both IPC attempts fail", async () => {
    const closeFailure = new Error("IPC disconnected");
    const close = vi.fn<() => Promise<ProjectCloseResult>>().mockRejectedValue(closeFailure);
    const reset = vi.fn<(warning: string) => void>();

    const error = await runProjectClose({
      transition: () => Promise.resolve(true),
      close,
      reset,
    }).catch((reason: unknown) => reason);

    expect(error).toBeInstanceOf(ProjectCloseUnconfirmedError);
    expect((error as Error).cause).toBe(closeFailure);
    expect(close).toHaveBeenCalledTimes(2);
    expect(reset).not.toHaveBeenCalled();
  });

  it("does not retry or wrap a reset failure", async () => {
    const close = vi.fn<() => Promise<ProjectCloseResult>>().mockResolvedValue({ warning: "" });
    const resetFailure = new Error("reset failed");
    const reset = vi.fn<(warning: string) => void>(() => {
      throw resetFailure;
    });

    await expect(
      runProjectClose({
        transition: () => Promise.resolve(true),
        close,
        reset,
      }),
    ).rejects.toBe(resetFailure);

    expect(close).toHaveBeenCalledTimes(1);
    expect(reset).toHaveBeenCalledTimes(1);
  });

  it("resets only after a completed close and forwards its warning", async () => {
    const calls: string[] = [];

    await runProjectClose({
      transition: () => {
        calls.push("transition");
        return Promise.resolve(true);
      },
      close: () => {
        calls.push("close");
        return completedClose("release failed");
      },
      reset: (warning) => {
        calls.push(`reset:${warning}`);
      },
    });

    expect(calls).toEqual(["transition", "close", "reset:release failed"]);
  });
});

describe("openAndActivateProject", () => {
  const manifest: Manifest = {
    version: 2,
    lastSaved: "2026-11-30T00:00:00Z",
    title: "Lantern Test",
    manuscript: [
      {
        id: "11111111-1111-4111-8111-111111111111",
        type: "markdown",
        path: "content/Dummy.md",
        export: true,
      },
    ],
  };

  it("quietly leaves the workspace empty when a restored project cannot be opened", async () => {
    const activate = vi.fn<(opened: Manifest) => Promise<void>>();

    await expect(
      openAndActivateProject({
        open: () => Promise.reject(new Error("project folder is missing")),
        activate,
        quietOpenFailure: true,
      }),
    ).resolves.toBeUndefined();

    expect(activate).not.toHaveBeenCalled();
  });

  it("propagates a chapter error after a restored project activates", async () => {
    const activate = vi
      .fn<(opened: Manifest) => Promise<void>>()
      .mockRejectedValue(new Error("read chapter: permission denied"));

    await expect(
      openAndActivateProject({
        open: () => Promise.resolve(manifest),
        activate,
        quietOpenFailure: true,
      }),
    ).rejects.toThrow("read chapter: permission denied");

    expect(activate).toHaveBeenCalledWith(manifest);
  });

  it("propagates open failures for ordinary manual project switching", async () => {
    const activate = vi.fn<(opened: Manifest) => Promise<void>>();

    await expect(
      openAndActivateProject({
        open: () => Promise.reject(new Error("project folder is missing")),
        activate,
        quietOpenFailure: false,
      }),
    ).rejects.toThrow("project folder is missing");

    expect(activate).not.toHaveBeenCalled();
  });
});
