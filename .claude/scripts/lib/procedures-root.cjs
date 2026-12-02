"use strict";

// Where the procedures package is on this machine: ZERO_PROCEDURES_ROOT, else the root
// .claude/procedures.local.json records (written by the package's install.cjs --shims), else, in a linked git
// worktree, which has no record of its own, the record of the main checkout it was added from. Each tool's
// .claude/scripts/<tool>.cjs is one line through this file. Written by the procedures package; edit freely.

const fs = require("node:fs");
const path = require("node:path");

function readRecord(file) {
  try {
    return path.resolve(JSON.parse(fs.readFileSync(file, "utf8")).root);
  } catch {
    return null;
  }
}

// The main checkout's record, read from the worktree's .git file and its gitdir's commondir by hand (what
// `git rev-parse --git-common-dir` names), so a hook's stripped environment with no git on PATH finds it too.
function mainCheckoutRecord(workspace) {
  try {
    const pointer = /^gitdir:\s*(.+)$/m.exec(fs.readFileSync(path.join(workspace, ".git"), "utf8"));
    if (!pointer) return null;
    const gitdir = path.resolve(workspace, pointer[1].trim());
    const common = path.resolve(gitdir, fs.readFileSync(path.join(gitdir, "commondir"), "utf8").trim());
    return path.join(path.dirname(common), ".claude", "procedures.local.json");
  } catch {
    return null;
  }
}

// workspace: the directory holding .claude/ (default: the one this file is in).
function root(workspace = path.join(__dirname, "..", "..", "..")) {
  if (process.env.ZERO_PROCEDURES_ROOT) return path.resolve(process.env.ZERO_PROCEDURES_ROOT);
  const own = path.join(workspace, ".claude", "procedures.local.json");
  const found = readRecord(own);
  if (found) return found;
  const main = mainCheckoutRecord(workspace);
  const viaMain = main && readRecord(main);
  if (viaMain) return viaMain;
  throw new Error("the procedures package is not installed on this machine: no ZERO_PROCEDURES_ROOT, no record at " + own + (main ? " or at " + main + ", the main checkout's" : "") + ". Run the package's install.cjs --workspace <the main checkout> --shims in the main checkout, or set ZERO_PROCEDURES_ROOT");
}

module.exports = { root, at: (relative) => path.join(root(), relative) };
