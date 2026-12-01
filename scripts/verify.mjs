#!/usr/bin/env node

// Full non-mutating repository verification. Checks run independently so one
// failure does not hide the others; race tests run last. On Windows, this
// verifier is the only caller that may start an unavailable local Docker
// Desktop engine, and only after inspecting a strict Desktop pipe endpoint.

import { spawn, spawnSync } from "node:child_process";
import { existsSync } from "node:fs";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const isWindows = process.platform === "win32";
const comspec = process.env.ComSpec || "cmd.exe";
const windowsCmd = (commandLine) => ({ command: comspec, args: ["/d", "/v:off", "/s", "/c", commandLine] });

const DOCKER_READY_LIMIT_MS = 90_000;
const DOCKER_PROBE_LIMIT_MS = 10_000;
const DOCKER_POLL_LIMIT_MS = 5_000;
const DOCKER_START_LIMIT_MS = 30_000;
const DOCKER_STOP_LIMIT_MS = 30_000;
const DOCKER_POLL_INTERVAL_MS = 1_000;
const RACE_MODE = "all"; // Shared batch interface for full verification.
const MAX_TAIL_CHARS = 12_000;
const MAX_DIAGNOSTIC_LINES = 10;
const SUMMARY_WIDTH = 72;

const LOCAL_DESKTOP_PIPES = new Set([
  "npipe:////./pipe/dockerDesktopLinuxEngine",
  "npipe:////./pipe/dockerDesktopWindowsEngine",
]);

const defineCheck = (label, command, args, extra = {}) => ({
  label,
  commandLine: [command, ...args].join(" "),
  command,
  args,
  ...extra,
});
const checks = [
  defineCheck("Go format", "golangci-lint", ["fmt", "--diff"]),
  defineCheck("Go lint", "golangci-lint", ["run", "./..."]),
  defineCheck("Go tests", "go", ["test", "./..."]),
  defineCheck("Frontend verify", "npm", ["--prefix", "frontend", "run", "verify"], { useWindowsCmd: true }),
  defineCheck("Frontend tests", "npm", ["--prefix", "frontend", "run", "test"], { useWindowsCmd: true }),
];
const TOTAL_CHECKS = checks.length + 1;

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
const remainingMs = (deadline) => Math.max(0, deadline - Date.now());
const timedOut = (result) => result.error?.code === "ETIMEDOUT" || result.signal === "SIGKILL";
const endpoint = (eligible, description) => ({ eligible, description });

function lastLines(text, limit) {
  const lines = text.trimEnd().split(/\r?\n/);
  return lines.length <= limit ? lines : ["... (earlier output omitted)", ...lines.slice(-limit)];
}

function docker(args, timeoutMs) {
  return spawnSync("docker", args, {
    cwd: repoRoot,
    env: process.env,
    timeout: Math.max(1, timeoutMs),
    killSignal: "SIGKILL",
    windowsHide: true,
    encoding: "utf8",
  });
}

function describeDocker(result) {
  if (timedOut(result)) {
    return "command timed out";
  }
  return `${result.stdout || ""}${result.stderr || ""}`.trim() || "(no output)";
}

function inspectContext(name, deadline) {
  const result = docker(
    ["context", "inspect", "--format", "{{.Endpoints.docker.Host}}", name],
    Math.min(DOCKER_PROBE_LIMIT_MS, remainingMs(deadline)),
  );
  if (remainingMs(deadline) === 0) {
    return endpoint(false, `inspecting Docker context "${name}" timed out`);
  }
  if (result.status !== 0) {
    return endpoint(false, `could not inspect Docker context "${name}": ${describeDocker(result)}`);
  }
  const host = (result.stdout || "").trim();
  return LOCAL_DESKTOP_PIPES.has(host)
    ? endpoint(true, `Docker context "${name}" uses ${host}`)
    : endpoint(false, `Docker context "${name}" is not a local Docker Desktop pipe (${host || "no Host"})`);
}

// DOCKER_CONTEXT takes precedence over DOCKER_HOST. Inspect the selected
// context's formatted endpoint; a failed inspect never falls back to its name.
function resolveEndpoint(deadline) {
  const context = (process.env.DOCKER_CONTEXT || "").trim();
  if (context !== "") {
    return inspectContext(context, deadline);
  }

  const host = (process.env.DOCKER_HOST || "").trim();
  if (host !== "") {
    return LOCAL_DESKTOP_PIPES.has(host)
      ? endpoint(true, `DOCKER_HOST is ${host}`)
      : endpoint(false, `DOCKER_HOST is not a local Docker Desktop pipe (${host})`);
  }

  const show = docker(["context", "show"], Math.min(DOCKER_PROBE_LIMIT_MS, remainingMs(deadline)));
  if (remainingMs(deadline) === 0) {
    return endpoint(false, "Docker context lookup timed out");
  }
  if (show.status !== 0) {
    return endpoint(false, `could not read the active Docker context: ${describeDocker(show)}`);
  }
  const name = (show.stdout || "").trim();
  return name === "" ? endpoint(false, "no active Docker context") : inspectContext(name, deadline);
}

function dockerTimeoutReason(detail) {
  return `Docker did not become ready within ${DOCKER_READY_LIMIT_MS / 1000} seconds. ${detail} Start Docker Desktop manually, wait until \`docker info\` succeeds, then rerun.`;
}

function desktopIsStopped(deadline) {
  const result = docker(
    ["desktop", "status", "--format", "json"],
    Math.min(DOCKER_START_LIMIT_MS, remainingMs(deadline)),
  );
  if (result.status !== 0) {
    return /Could not retrieve status\. Is Docker Desktop running\?/i.test(`${result.stdout}\n${result.stderr}`);
  }
  try {
    return JSON.parse(result.stdout)?.Status === "stopped";
  } catch {
    return false;
  }
}

async function ensureDocker(signal) {
  const deadline = Date.now() + DOCKER_READY_LIMIT_MS;
  const initial = docker(["info"], Math.min(DOCKER_PROBE_LIMIT_MS, remainingMs(deadline)));
  if (initial.status === 0) {
    return { ok: true };
  }
  if (remainingMs(deadline) === 0) {
    return { ok: false, reason: dockerTimeoutReason("The initial Docker probe used the budget.") };
  }

  const cli = docker(["--version"], Math.min(DOCKER_PROBE_LIMIT_MS, remainingMs(deadline)));
  if (timedOut(cli)) {
    return { ok: false, reason: dockerTimeoutReason("The Docker CLI probe timed out.") };
  }
  if (cli.status !== 0) {
    return {
      ok: false,
      reason:
        "Docker CLI is unavailable. Install Docker Desktop, make sure `docker --version` works, then rerun `node scripts/verify.mjs`.",
    };
  }

  const selected = resolveEndpoint(deadline);
  console.log(`Docker is unavailable: ${selected.description}.`);
  if (!selected.eligible) {
    return {
      ok: false,
      reason: `${selected.description}. Start the configured Docker engine manually, then rerun.`,
    };
  }

  const wasStopped = desktopIsStopped(deadline);
  if (wasStopped) {
    console.log("Starting Docker Desktop once...");
    const start = docker(["desktop", "start", "--detach"], Math.min(DOCKER_START_LIMIT_MS, remainingMs(deadline)));
    if (start.status !== 0 || start.error) {
      return {
        ok: false,
        reason: `Docker Desktop startup could not be confirmed: ${describeDocker(start)}. Check Desktop before retrying; close it manually if this request started it and you no longer need it.`,
      };
    }
  } else {
    console.log("Docker Desktop is not confirmed stopped; waiting for its engine without restarting it...");
  }

  let last = null;
  while (remainingMs(deadline) > 0 && !signal.aborted) {
    await sleep(Math.min(DOCKER_POLL_INTERVAL_MS, remainingMs(deadline)));
    if (remainingMs(deadline) === 0 || signal.aborted) {
      break;
    }
    last = docker(["info"], Math.min(DOCKER_POLL_LIMIT_MS, remainingMs(deadline)));
    if (last.status === 0) {
      return { ok: true, startedDesktop: wasStopped };
    }
  }
  const detail = last ? `Last probe: ${describeDocker(last)}.` : "No readiness probe completed.";
  const reason = signal.aborted ? "Docker readiness was interrupted." : dockerTimeoutReason(detail);
  return { ok: false, reason, startedDesktop: wasStopped };
}

function classifyExit(exitCode, signal) {
  if (exitCode === 0) {
    return { status: "PASS", reason: "" };
  }
  if (exitCode === null) {
    return { status: "FAIL", reason: `Command ended without an exit code${signal ? ` (signal ${signal})` : ""}.` };
  }
  return { status: "FAIL", reason: `Command exited with code ${exitCode}.` };
}

function spawnSpec(check) {
  return isWindows && check.useWindowsCmd ? windowsCmd(check.commandLine) : check;
}

function resultFor(check, startedAt, fields) {
  return { label: check.label, commandLine: check.commandLine, durationMs: Date.now() - startedAt, tail: "", ...fields };
}

function executeCommand(check, startedAt, signal) {
  const spec = spawnSpec(check);
  return new Promise((resolve) => {
    let tail = "";
    let settled = false;
    const finish = (fields) => {
      if (settled) {
        return;
      }
      settled = true;
      console.log("");
      resolve(resultFor(check, startedAt, { tail, ...fields }));
    };
    const fail = (reason) => finish({ status: "FAIL", exitCode: null, reason });
    const capture = (stream) => (chunk) => {
      const text = chunk.toString();
      stream.write(text);
      tail = (tail + text).slice(-MAX_TAIL_CHARS);
    };

    let child;
    try {
      child = spawn(spec.command, spec.args, {
        cwd: repoRoot,
        env: process.env,
        windowsHide: true,
        windowsVerbatimArguments: Boolean(spec.windowsVerbatimArguments),
        signal,
        stdio: ["ignore", "pipe", "pipe"],
      });
    } catch (error) {
      fail(`Could not start the command: ${error.message}`);
      return;
    }

    child.stdout.on("data", capture(process.stdout));
    child.stderr.on("data", capture(process.stderr));
    child.on("error", (error) => {
      if (error.name === "AbortError") {
        child.stdout.destroy();
        child.stderr.destroy();
        fail("Command was interrupted.");
      } else {
        fail(`Could not start the command: ${error.message}`);
      }
    });
    child.on("close", (code, signal) => {
      const exitCode = code === null ? null : code;
      finish({ ...classifyExit(exitCode, signal), exitCode });
    });
  });
}

function printCheck(check, index) {
  console.log(`[${index}/${TOTAL_CHECKS}] ${check.label}`);
  console.log(`$ ${check.commandLine}`);
}

function raceCheck() {
  return isWindows
    ? {
        label: "Go race",
        commandLine: `scripts\\race-windows.bat ${RACE_MODE} --docker-ready`,
        useWindowsCmd: true,
      }
    : defineCheck("Go race", "go", ["test", "-race", "./..."]);
}

async function runRace(index) {
  const check = raceCheck();
  printCheck(check, index);
  const startedAt = Date.now();
  if (!isWindows) {
    return executeCommand(check, startedAt);
  }

  const batchPath = path.join(repoRoot, "scripts", "race-windows.bat");
  if (!existsSync(batchPath)) {
    return resultFor(check, startedAt, {
      status: "FAIL",
      exitCode: null,
      reason: `Missing shared race helper: ${batchPath}`,
    });
  }

  console.log("Preparing the Windows Docker race check...");
  const interruption = new AbortController();
  const interrupt = () => interruption.abort();
  process.on("SIGINT", interrupt);
  process.on("SIGTERM", interrupt);
  let dockerReady;
  let result;
  try {
    dockerReady = await ensureDocker(interruption.signal);
    if (dockerReady.ok) {
      result = await executeCommand(check, startedAt, interruption.signal);
    } else {
      result = resultFor(check, startedAt, { status: "BLOCKED", exitCode: 2, reason: dockerReady.reason });
    }
  } finally {
    if (dockerReady?.startedDesktop) {
      console.log("Stopping Docker Desktop started by this run...");
      const stop = docker(["desktop", "stop"], DOCKER_STOP_LIMIT_MS);
      if (stop.status !== 0) {
        const reason = `Docker Desktop shutdown failed: ${describeDocker(stop)}. Close Docker Desktop manually.`;
        console.error(reason);
        if (result) {
          if (result.status === "PASS") {
            result.status = "FAIL";
            result.exitCode = null;
          }
          result.reason = [result.reason, reason].filter(Boolean).join(" ");
        }
      }
    }
    process.off("SIGINT", interrupt);
    process.off("SIGTERM", interrupt);
  }
  return result;
}

function printSummary(results) {
  const failed = results.filter((result) => result.status === "FAIL");
  const blocked = results.filter((result) => result.status === "BLOCKED");
  const passed = results.filter((result) => result.status === "PASS");

  console.log("=".repeat(SUMMARY_WIDTH));
  console.log("Verification summary");
  console.log("=".repeat(SUMMARY_WIDTH));
  for (const result of results) {
    const exit = result.exitCode === null ? "n/a" : String(result.exitCode);
    const duration = `${(result.durationMs / 1000).toFixed(1)}s`;
    console.log(`[${result.status.padEnd(7)}] ${result.label.padEnd(16)} exit ${exit.padEnd(4)} ${duration.padStart(6)}  ${result.commandLine}`);
  }

  const diagnostics = results.filter((result) => result.status !== "PASS");
  if (diagnostics.length > 0) {
    console.log("-".repeat(SUMMARY_WIDTH));
    console.log("Diagnostics");
    for (const result of diagnostics) {
      console.log(`[${result.status}] ${result.label}`);
      console.log(`  ${result.reason || "Check failed; see output above."}`);
      if (result.status === "FAIL" && result.tail.trim() !== "") {
        for (const line of lastLines(result.tail, MAX_DIAGNOSTIC_LINES)) {
          console.log(`  ${line}`);
        }
      }
    }
  }

  let exitCode = 0;
  let label = "PASS";
  if (failed.length > 0) {
    label = blocked.length > 0 ? `FAIL (${blocked.length} blocked)` : "FAIL";
    exitCode = 1;
  } else if (blocked.length > 0) {
    label = "BLOCKED";
    exitCode = 2;
  }
  console.log("-".repeat(SUMMARY_WIDTH));
  console.log(`Result: ${label} (${passed.length} passed, ${failed.length} failed, ${blocked.length} blocked)`);
  console.log(`Exit code: ${exitCode}`);
  console.log("=".repeat(SUMMARY_WIDTH));
  return exitCode;
}

async function main() {
  console.log("=".repeat(SUMMARY_WIDTH));
  console.log("fluoWrite repository verification");
  console.log(`Repository: ${repoRoot}`);
  console.log(`Platform:   ${process.platform}`);
  console.log("=".repeat(SUMMARY_WIDTH));
  console.log("");

  if (!existsSync(path.join(repoRoot, "frontend", "dist"))) {
    console.warn("WARNING: frontend/dist is missing; build it first with `npm --prefix frontend run build` or `wails3 build`.");
    console.warn("         The verifier does not generate it, and Go checks may fail.");
    console.warn("");
  }

  const results = [];
  for (const [index, check] of checks.entries()) {
    printCheck(check, index + 1);
    results.push(await executeCommand(check, Date.now()));
  }
  results.push(await runRace(checks.length + 1));
  process.exitCode = printSummary(results);
}

await main();
