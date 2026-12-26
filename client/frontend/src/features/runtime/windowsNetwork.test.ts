import { describe, expect, it } from "vitest";
import type { WindowsNetworkReport } from "../../types/runtime";
import { enWindowsNetwork, zhWindowsNetwork } from "../../i18n/locales/windows-network";
import { networkRows, networkSummary } from "./windowsNetwork";
import { platformFailureMessageKey } from "./runtimePresentation";

const local: WindowsNetworkReport = {
  adapter: "ready", route: "ready", proxy: "off", pac: "off", listener: "ready",
  dns: "ready", https: "", refresh: "done", cache: "", retried: false,
};

describe("Windows network diagnostics", () => {
  it("distinguishes local readiness, a tested path and overrides", () => {
    expect(networkSummary(local)).toBe("pending");
    expect(networkRows(local).find(r => r.key === "dns")?.result).toBe("dnsReady");
    expect(networkSummary({ ...local, https: "passed" })).toBe("passed");
    expect(networkSummary({ ...local, https: "passed", pac: "configured" })).toBe("conflict");
    expect(networkSummary({ ...local, proxy: "redirected" })).toBe("redirected");
    expect(networkSummary({ ...local, proxy: "redirected", https: "failed" })).toBe("warning");
    expect(networkSummary({ ...local, route: "different" })).toBe("warning");
    expect(networkSummary({ ...local, proxy: "mismatch" })).toBe("warning");
    expect(networkSummary({ ...local, pac: "auto" })).toBe("pending");
    expect(networkSummary({ ...local, route: "manual" })).toBe("pending");
  });

  it("omits unused checks and translates every result", () => {
    const rows = networkRows({ ...local, adapter: "", route: "", proxy: "managed" });
    expect(rows.map(r => r.key)).toEqual(["listener", "proxy", "pac", "dns", "https", "refresh"]);
    expect(platformFailureMessageKey("windows_tun_not_ready")).toBe("windowsNetwork.tunFailed");
    for (const key of ["labels", "summary", "result"] as const) {
      expect(Object.keys(zhWindowsNetwork[key]).sort()).toEqual(Object.keys(enWindowsNetwork[key]).sort());
    }
  });
});
