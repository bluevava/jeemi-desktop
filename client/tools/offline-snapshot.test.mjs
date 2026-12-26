import assert from "node:assert/strict";
import { test } from "node:test";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { gzipSync } from "node:zlib";
import { buildPlan } from "./build.mjs";
import { platforms, sha256, targetFor } from "./release-common.mjs";
import {
  archiveName,
  payloadDirectory,
  stageFull,
  verifyArchives,
} from "./release.mjs";
import {
  collectSnapshot,
  dbRecord,
  download,
  hash,
  prepareSnapshot,
  readSnapshot,
  releaseAsset,
} from "./offline-snapshot.mjs";

const date = new Date("2026-12-16T12:34:00Z");
const license = readFileSync(
  new URL("./licenses/V2Fly-MIT.txt", import.meta.url),
  "utf8",
).replaceAll("\r\n", "\n");
const coreTag = "v1.2.3";
const siteTag = "20261215000000";

function temporary(t) {
  const root = mkdtempSync(join(tmpdir(), "jeemi-snapshot-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  return root;
}

function fixtures() {
  const bodies = new Map();
  function release(repo, tag, files) {
    const assets = Object.entries(files).map(([name, bytes]) => {
      const browser_download_url =
        "https://github.com/" + repo + "/releases/download/" + tag + "/" + name;
      bodies.set(browser_download_url, bytes);
      return {
        name,
        browser_download_url,
        size: bytes.length,
        digest: "sha256:" + hash(bytes),
      };
    });
    return { tag_name: tag, assets, draft: false, prerelease: false };
  }
  const files = {};
  for (const arch of ["amd64", "arm64"]) {
    const cpu = arch === "amd64" ? "amd64-compatible" : "arm64";
    const mac = Buffer.alloc(128);
    mac.writeUInt32LE(0xfeedfacf, 0);
    mac.writeUInt32LE(arch === "amd64" ? 0x01000007 : 0x0100000c, 4);
    const linux = Buffer.alloc(128);
    linux.set([127, 69, 76, 70, 2, 1]);
    linux.writeUInt16LE(arch === "amd64" ? 62 : 183, 18);
    files["mihomo-darwin-" + cpu + "-" + coreTag + ".gz"] = gzipSync(mac);
    files["mihomo-linux-" + cpu + "-" + coreTag + ".gz"] = gzipSync(linux);
    files["mihomo-windows-" + cpu + "-" + coreTag + ".zip"] = Buffer.from(
      "fixture " + cpu,
    );
  }
  const core = release("MetaCubeX/mihomo", coreTag, files);
  const site = release("v2fly/domain-list-community", siteTag, {
    "dlc.dat": "site",
    "dlc.dat.sha256sum": hash("site") + "  dlc.dat\n",
  });
  const db = release("lwpk110/free-geoip-databases", "dbip-20261215", {
    "dbip-country-lite-2026-12.mmdb": "DBIP-Country-Lite",
    "dbip-asn-lite-2026-12.mmdb": "DBIP-ASN-Lite (compat=GeoLite2-ASN)",
  });
  for (const asset of db.assets) {
    bodies.set(
      "https://download.db-ip.com/free/" + asset.name + ".gz",
      gzipSync(bodies.get(asset.browser_download_url)),
    );
    bodies.delete(asset.browser_download_url);
  }
  const api = "https://api.github.com/repos/";
  bodies.set(api + "MetaCubeX/mihomo/releases/latest", JSON.stringify(core));
  bodies.set(
    api + "v2fly/domain-list-community/releases/latest",
    JSON.stringify(site),
  );
  bodies.set(
    api + "lwpk110/free-geoip-databases/releases?per_page=100",
    JSON.stringify([db]),
  );
  const licenseURL =
    "https://raw.githubusercontent.com/v2fly/domain-list-community/" +
    siteTag +
    "/LICENSE";
  bodies.set(licenseURL, license);
  bodies.set(
    "https://raw.githubusercontent.com/MetaCubeX/mihomo/" +
      coreTag +
      "/LICENSE",
    readFileSync(
      new URL("../internal/config/presets/data/LICENSE.txt", import.meta.url),
      "utf8",
    ).replaceAll("\r\n", "\n"),
  );
  const get = async (url, limit) => {
    assert.ok(bodies.has(url), "unexpected URL " + url);
    const value = Buffer.from(bodies.get(url));
    assert.ok(value.length <= limit);
    return value;
  };
  return { core, db, get, bodies, licenseURL };
}

test("one release snapshot supplies six pairs, signed Mac resources and complete notices", async (t) => {
  const root = temporary(t);
  const snapshot = join(root, "snapshot");
  const out = join(root, "out");
  mkdirSync(snapshot);
  mkdirSync(out);
  await collectSnapshot(snapshot, fixtures().get, date);
  for (const platform of Object.keys(platforms))
    for (const arch of ["amd64", "arm64"]) {
      const target = targetFor(platform, arch);
      const { pin, manifest } = readSnapshot(snapshot, target);
      const plan = buildPlan(target, "1.2.3", "a".repeat(64), pin);
      assert.ok(plan.gui.join(" ").includes("offline.encoded=" + pin));
      assert.equal(
        plan.helper.join(" ").includes("offline.encoded=" + pin),
        platform === "macos",
      );
      const source = join(root, target.directory);
      const full = source + "-full";
      mkdirSync(source);
      const record = {
        version: "1.2.3",
        platform,
        architecture: arch,
        files: [],
        macosNetworkHelper: { signing: "ad-hoc", notarized: false },
        offlineDigest: hash(Buffer.from(pin, "base64url")),
      };
      writeFileSync(join(source, "release.json"), JSON.stringify(record));
      writeFileSync(join(source, "SHA256SUMS"), "fixture");
      const signed = [];
      stageFull(source, full, target, snapshot, (cmd, args) => {
        assert.equal(cmd, "/usr/bin/codesign");
        assert.ok(
          existsSync(join(full, payloadDirectory(target), "manifest.json")),
        );
        signed.push(args[0]);
      });
      assert.deepEqual(
        signed,
        platform === "macos" ? ["--force", "--verify"] : [],
      );
      assert.ok(!existsSync(join(source, payloadDirectory(target))));
      const payload = join(full, payloadDirectory(target));
      assert.equal(
        sha256(join(payload, "manifest.json")),
        record.offlineDigest,
      );
      assert.equal(
        sha256(join(payload, manifest.core.name)),
        manifest.core.sha256,
      );
      assert.match(readFileSync(join(payload, "NOTICE.txt"), "utf8"), /DB-IP/);
      for (const isFull of [false, true]) {
        const name = archiveName("1.2.3", target, isFull);
        const path = join(out, name);
        writeFileSync(path, name);
        writeFileSync(path + ".sha256", sha256(path) + "  " + name + "\n");
        writeFileSync(
          path + ".release.json",
          readFileSync(join(isFull ? full : source, "release.json")),
        );
      }
    }
  const checked = verifyArchives(out, "1.2.3");
  assert.equal(checked.expected.length, 36);
  assert.equal(checked.coreVersion, coreTag);
  const changed = join(
    out,
    archiveName("1.2.3", targetFor("macos", "arm64"), true),
  );
  const record = readFileSync(changed + ".release.json");
  const damaged = JSON.parse(record);
  damaged.files = damaged.files.filter((f) => !f.path.endsWith("/ASN.mmdb"));
  writeFileSync(changed + ".release.json", JSON.stringify(damaged));
  assert.throws(() => verifyArchives(out, "1.2.3"), /ASN.mmdb/);
  writeFileSync(changed + ".release.json", record);
  writeFileSync(changed, "corrupted");
  assert.throws(() => verifyArchives(out, "1.2.3"), /摘要/);
});

test("no prerelease, unexpected repository, stale DB-IP or unchecked bytes", async (t) => {
  const root = temporary(t);
  const { core, db, bodies, get, licenseURL } = fixtures();
  const asset = core.assets[0];
  for (const release of [
    { ...core, prerelease: true },
    { ...core, draft: true },
    { ...core, assets: [asset, asset] },
    { ...core, assets: [{ ...asset, digest: null }] },
  ])
    assert.throws(() =>
      releaseAsset("MetaCubeX/mihomo", release, asset.name, 9999),
    );
  assert.throws(() => releaseAsset("other/repo", core, asset.name, 9999));
  assert.throws(() => dbRecord([db], "asn", new Date("2027-03-01")), /过期/);
  bodies.set(asset.browser_download_url, Buffer.alloc(asset.size));
  await assert.rejects(collectSnapshot(root, get, date), /SHA-256/);
  bodies.set(licenseURL, "another license");
  const output = join(root, "bad");
  await assert.rejects(prepareSnapshot(output, get), /许可证/);
  assert.equal(existsSync(output), false);
});

test("bounded downloads reject redirects outside the permitted hosts and partial bodies", async () => {
  const signal = new AbortController().signal;
  const url = "https://github.com/example";
  for (const response of [
    new Response("abcd"),
    new Response("x", { headers: { "content-length": "2" } }),
    new Response("x", { status: 206 }),
    Response.redirect("https://example.org/"),
  ]) {
    await assert.rejects(download(url, 3, signal, async () => response));
  }
  assert.equal(
    (
      await download(url, 3, signal, async () => new Response("abc"))
    ).toString(),
    "abc",
  );
});
