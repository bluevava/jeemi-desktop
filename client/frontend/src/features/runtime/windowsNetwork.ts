import type { WindowsNetworkReport } from "../../types/runtime";

const rowKeys = ["adapter", "route", "listener", "proxy", "pac", "dns", "https", "refresh", "cache"] as const;
const warnings = new Set(["absent", "down", "noAddress", "different", "missing", "refused", "failed", "changed", "stale", "repairFailed", "unknown", "skipped", "mismatch"]);

export function networkRows(report: WindowsNetworkReport) {
  return rowKeys.filter(key => report[key] || key === "https").map(key => {
    const result = key === "dns" && report.dns === "ready" ? "dnsReady" : report[key] || "pending";
    return { key, result, warning: warnings.has(result) };
  });
}

export function networkSummary(report: WindowsNetworkReport) {
  if (networkRows(report).some(row => row.warning)) return "warning";
  if (report.pac === "configured" || report.proxy === "other") return "conflict";
  if (report.proxy === "redirected") return "redirected";
  return report.https === "passed" ? "passed" : "pending";
}
