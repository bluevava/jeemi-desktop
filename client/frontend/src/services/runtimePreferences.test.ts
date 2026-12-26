import { afterEach, expect, it, vi } from "vitest";

import { getRuntimePreferences, restoreRuntimeDefaults } from "./appBridge";

afterEach(() => vi.unstubAllGlobals());

it("requests the current Go defaults in a single explicit operation", async () => {
  vi.stubGlobal("window", {});
  const defaults = await getRuntimePreferences();
  const restore = vi.fn().mockResolvedValue(defaults);
  const save = vi.fn();
  vi.stubGlobal("window", {
    go: { desktop: { App: {
      GetRuntimePreferences: async () => ({ ...defaults, findProcessMode: "strict" }),
      RestoreRuntimeDefaults: restore,
      SaveRuntimePreferences: save,
    } } },
  });
  expect((await getRuntimePreferences()).findProcessMode).toBe("strict");
  expect(restore).not.toHaveBeenCalled();
  await expect(restoreRuntimeDefaults()).resolves.toBe(defaults);
  expect(restore.mock.calls).toEqual([[]]);
  expect(save).not.toHaveBeenCalled();
});

it("does not report a successful restore without a desktop bridge", async () => {
  vi.stubGlobal("window", {});
  await expect(restoreRuntimeDefaults()).rejects.toThrow("Wails backend is unavailable");
});

it("uses the new Home defaults in browser previews", async () => {
  vi.stubGlobal("window", {});
  const preferences = await getRuntimePreferences();
  expect(preferences).toMatchObject({
    findProcessMode: "always",
    dnsFakeIpRange: "198.18.0.1/16",
    dnsFakeIpRange6: "fc00::/18",
    dnsNameservers: [
      "https://dns.alidns.com/dns-query",
      "https://dns.google/dns-query",
      "223.5.5.5",
      "114.114.114.114",
    ],
    dnsNameserverEnabled: true,
    dnsFakeIpFilterEnabled: true,
    dnsProxyServerNameserverEnabled: false,
    dnsNameserverPolicyEnabled: false,
    dnsProxyServerNameserverPolicyEnabled: false,
    dnsUseHosts: false,
    tunRouteExcludeAddressEnabled: false,
  });
  const modes = Object.entries(preferences).filter(([key]) => key.endsWith("Merge"));
  expect(modes).toHaveLength(7);
  for (const [key, mode] of modes) expect(mode, key).toBe("append");
});
