#!/usr/bin/env node
/**
 * CLI bridge: reads JSON from stdin, writes rendered Mappe HTML to stdout.
 * Input: { snapshot, token, appUrl, preview }
 */
import { readFileSync } from "node:fs";
import { renderMappeHtml } from "./mappe.bundle.mjs";

const raw = readFileSync(0, "utf8");
let input;
try {
  input = JSON.parse(raw);
} catch (err) {
  console.error("invalid JSON:", err.message);
  process.exit(2);
}

if (!input || typeof input.snapshot !== "object" || !input.snapshot) {
  console.error("missing snapshot");
  process.exit(2);
}

const token = String(input.token || "preview");
const appUrl = String(input.appUrl || "");
const preview = Boolean(input.preview);
const html = renderMappeHtml(input.snapshot, token, appUrl, { preview });
process.stdout.write(html);
