import { createHash } from "node:crypto";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  renameSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { dirname, join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { gunzipSync } from "node:zlib";
import { platforms, targetFor, validateBinary } from "./release-common.mjs";

const coreRepo = "MetaCubeX/mihomo";
const siteRepo = "v2fly/domain-list-community";
// Only used for independent SHA-256/size records of the original DB-IP Lite
// files. Never import GeoLite or other database content from this repository.
const checksumRepo = "lwpk110/free-geoip-databases";
const coreLicense =
  "3972dc9744f6499f0f9b2dbf76696f2ae7ad8af9b23dde66d6af86c9dfb36986";
const siteLicense =
  "b9d84a22870d3f21c91a4c6e410c9cc51d00902f5233ad0c84011479244bf7d2";
const coreLimit = 256 << 20;
const geoLimit = 192 << 20;
const api = "https://api.github.com/repos/";
const hosts = new Set([
  "api.github.com",
  "github.com",
  "objects.githubusercontent.com",
  "release-assets.githubusercontent.com",
  "raw.githubusercontent.com",
  "download.db-ip.com",
]);

export const hash = (bytes) => createHash("sha256").update(bytes).digest("hex");

export async function download(url, limit, signal, request = fetch) {
  const timeout = AbortSignal.any([signal, AbortSignal.timeout(120000)]);
  let next = new URL(url);
  for (let count = 0; count < 6; count++) {
    if (
      next.protocol !== "https:" ||
      !hosts.has(next.host) ||
      next.username ||
      next.password
    )
      throw new Error("离线资源重定向地址无效");
    const headers = { "Accept-Encoding": "identity" };
    if (next.host === "api.github.com" && process.env.GH_TOKEN)
      headers.Authorization = "Bearer " + process.env.GH_TOKEN;
    const response = await request(next, {
      redirect: "manual",
      signal: timeout,
      headers,
    });
    if ([301, 302, 303, 307, 308].includes(response.status)) {
      await response.body?.cancel();
      const location = response.headers.get("location");
      if (!location) throw new Error("离线资源缺少重定向地址");
      next = new URL(location, next);
      continue;
    }
    const length = response.headers.get("content-length");
    if (response.status !== 200 || (length != null && Number(length) > limit)) {
      await response.body?.cancel();
      throw new Error(
        "离线资源请求失败 " + next.host + " HTTP " + response.status,
      );
    }
    let size = 0;
    const chunks = [];
    for await (const chunk of response.body) {
      size += chunk.length;
      if (size > limit) throw new Error("离线资源超过大小限制");
      chunks.push(chunk);
    }
    if (!size || (length != null && Number(length) !== size))
      throw new Error("离线资源响应不完整");
    return Buffer.concat(chunks, size);
  }
  throw new Error("离线资源重定向次数过多");
}

export function coreName(target, version) {
  const system = target.host === "win32" ? "windows" : target.host;
  const arch = target.architecture === "amd64" ? "amd64-compatible" : "arm64";
  return (
    "mihomo-" +
    system +
    "-" +
    arch +
    "-" +
    version +
    (system === "windows" ? ".zip" : ".gz")
  );
}

export function releaseAsset(repo, release, name, limit) {
  const assets = release.assets.filter((item) => item.name === name);
  const item = assets[0];
  const url =
    "https://github.com/" +
    repo +
    "/releases/download/" +
    release.tag_name +
    "/" +
    name;
  if (
    release.draft ||
    release.prerelease ||
    assets.length !== 1 ||
    item.browser_download_url !== url ||
    !Number.isSafeInteger(item.size) ||
    item.size <= 0 ||
    item.size > limit ||
    !/^sha256:[a-f0-9]{64}$/.test(item.digest)
  )
    throw new Error("发布资产缺失或无法校验 " + name);
  return { name, url, size: item.size, sha256: item.digest.slice(7) };
}

export function checked(asset, bytes) {
  if (bytes.length !== asset.size || hash(bytes) !== asset.sha256)
    throw new Error("离线资源大小或 SHA-256 不匹配 " + asset.name);
  return bytes;
}

export function dbRecord(releases, kind, now) {
  const tag = releases
    .filter((r) => !r.draft && !r.prerelease && /^dbip-\d{8}$/.test(r.tag_name))
    .sort((a, b) => b.tag_name.localeCompare(a.tag_name))[0];
  if (!tag) throw new Error("没有 DB-IP Lite 摘要");
  const month = tag.tag_name.slice(5, 9) + "-" + tag.tag_name.slice(9, 11);
  const age = now - Date.parse(month + "-01T00:00:00Z");
  if (!Number.isFinite(age) || age < 0 || age > 45 * 86400000)
    throw new Error("DB-IP Lite 摘要已过期");
  const name = "dbip-" + kind + "-lite-" + month + ".mmdb";
  const asset = releaseAsset(checksumRepo, tag, name, geoLimit);
  return {
    ...asset,
    checksumURL: asset.url,
    url: "https://download.db-ip.com/free/" + name + ".gz",
  };
}

export async function collectSnapshot(directory, get, now = new Date()) {
  const json = async (path) => JSON.parse(await get(api + path, 8 << 20));
  const core = await json(coreRepo + "/releases/latest");
  const site = await json(siteRepo + "/releases/latest");
  const db = await json(checksumRepo + "/releases?per_page=100");
  if (
    !/^v\d+\.\d+\.\d+$/.test(core.tag_name) ||
    !/^\d{14}$/.test(site.tag_name)
  )
    throw new Error("离线资源版本格式有误");
  const fetchAsset = async (asset) =>
    checked(asset, await get(asset.url, asset.size));
  const geoSite = releaseAsset(siteRepo, site, "dlc.dat", geoLimit);
  const sidecar = releaseAsset(siteRepo, site, "dlc.dat.sha256sum", 4096);
  const sum = (await fetchAsset(sidecar))
    .toString("utf8")
    .trim()
    .split(/\s+/)[0];
  if (sum !== geoSite.sha256) throw new Error("GeoSite 发布者摘要不匹配");
  for (const [repo, tag, file, digest] of [
    [siteRepo, site.tag_name, "LICENSE-GeoSite.txt", siteLicense],
    [coreRepo, core.tag_name, "LICENSE-mihomo.txt", coreLicense],
  ]) {
    const license = await get(
      "https://raw.githubusercontent.com/" + repo + "/" + tag + "/LICENSE",
      65536,
    );
    if (hash(license) !== digest)
      throw new Error(repo + " 许可证发生变化，请复核分发条件");
    writeFileSync(join(directory, file), license);
  }
  writeFileSync(join(directory, "GeoSite.dat"), await fetchAsset(geoSite));
  const geoIP = dbRecord(db, "country", now);
  const asn = dbRecord(db, "asn", now);
  for (const [entry, file, type] of [
    [geoIP, "geoip.metadb", "DBIP-Country-Lite"],
    [asn, "ASN.mmdb", "DBIP-ASN-Lite (compat=GeoLite2-ASN)"],
  ]) {
    const body = gunzipSync(await get(entry.url, geoLimit), {
      maxOutputLength: entry.size,
    });
    checked(entry, body);
    if (!body.subarray(-131072).includes(type))
      throw new Error("不支持的 DB-IP 文件类型 " + file);
    writeFileSync(join(directory, file), body);
  }
  for (const platform of Object.keys(platforms)) {
    for (const arch of ["amd64", "arm64"]) {
      const target = targetFor(platform, arch);
      const asset = releaseAsset(
        coreRepo,
        core,
        coreName(target, core.tag_name),
        coreLimit,
      );
      const archive = await fetchAsset(asset);
      const manifest = {
        version: 1,
        target: target.host.replace("win32", "windows") + "-" + arch,
        createdAt: now.toISOString(),
        coreVersion: core.tag_name,
        core: asset,
        geoIP,
        geoSite,
        asn,
      };
      if (platform !== "windows") {
        const bytes = gunzipSync(archive, { maxOutputLength: 128 << 20 });
        validateBinary(bytes, platform, arch);
        if (platform === "macos")
          manifest.macBinary = { size: bytes.length, sha256: hash(bytes) };
      }
      writeFileSync(join(directory, asset.name), archive);
      writeFileSync(
        join(directory, target.directory + ".json"),
        JSON.stringify(manifest),
      );
    }
  }
}

export async function prepareSnapshot(output, request = download) {
  if (existsSync(output)) throw new Error("离线快照目录已存在");
  const stage = mkdtempSync(join(dirname(output), ".offline-"));
  const deadline = AbortSignal.timeout(12 * 60000);
  try {
    await collectSnapshot(stage, (url, limit) => request(url, limit, deadline));
    renameSync(stage, output);
  } finally {
    rmSync(stage, { recursive: true, force: true });
  }
}

export function validateSnapshot(m, target) {
  const valid = (entry, limit) =>
    Number.isSafeInteger(entry?.size) &&
    entry.size > 0 &&
    entry.size <= limit &&
    /^[a-f0-9]{64}$/.test(entry.sha256);
  const validDB = (entry, kind) =>
    valid(entry, geoLimit) &&
    new RegExp("^dbip-" + kind + "-lite-\\d{4}-\\d{2}\\.mmdb$").test(
      entry.name,
    ) &&
    entry.url === "https://download.db-ip.com/free/" + entry.name + ".gz";
  if (
    m?.version !== 1 ||
    !/^v\d+\.\d+\.\d+$/.test(m.coreVersion) ||
    !Number.isFinite(Date.parse(m.createdAt)) ||
    m.target !==
      target.host.replace("win32", "windows") + "-" + target.architecture ||
    !valid(m.core, coreLimit) ||
    m.core.name !== coreName(target, m.coreVersion) ||
    m.core.url !==
      "https://github.com/" +
        coreRepo +
        "/releases/download/" +
        m.coreVersion +
        "/" +
        m.core.name ||
    !validDB(m.geoIP, "country") ||
    !validDB(m.asn, "asn") ||
    !valid(m.geoSite, geoLimit) ||
    m.geoSite.name !== "dlc.dat" ||
    !/^https:\/\/github\.com\/v2fly\/domain-list-community\/releases\/download\/\d{14}\/dlc\.dat$/.test(
      m.geoSite.url,
    ) ||
    (target.platform === "macos" && !valid(m.macBinary, 128 << 20))
  )
    throw new Error("离线快照与平台或来源不匹配");
}

export function readSnapshot(directory, target) {
  const data = readFileSync(join(directory, target.directory + ".json"));
  if (data.length > 8192) throw new Error("离线快照清单过大");
  const m = JSON.parse(data);
  validateSnapshot(m, target);
  return { manifest: m, pin: data.toString("base64url") };
}

export function copyPayload(directory, target, output) {
  const { manifest: m } = readSnapshot(directory, target);
  mkdirSync(output, { recursive: true });
  for (const [name, asset] of [
    [m.core.name, m.core],
    ["geoip.metadb", m.geoIP],
    ["GeoSite.dat", m.geoSite],
    ["ASN.mmdb", m.asn],
  ])
    writeFileSync(
      join(output, name),
      checked(asset, readFileSync(join(directory, name))),
    );
  for (const [file, digest] of [
    ["LICENSE-GeoSite.txt", siteLicense],
    ["LICENSE-mihomo.txt", coreLicense],
  ]) {
    const license = readFileSync(join(directory, file));
    if (hash(license) !== digest) throw new Error("许可证不匹配 " + file);
    writeFileSync(join(output, file), license);
  }
  writeFileSync(join(output, "manifest.json"), JSON.stringify(m));
  writeFileSync(
    join(output, "NOTICE.txt"),
    [
      "mihomo " +
        m.coreVersion +
        " (MetaCubeX and contributors), GPLv3. Unmodified official archive.",
      "Corresponding source and build scripts: https://github.com/MetaCubeX/mihomo/tree/" +
        m.coreVersion,
      "Source archive: https://github.com/MetaCubeX/mihomo/archive/refs/tags/" +
        m.coreVersion +
        ".tar.gz",
      "GeoSite.dat: V2Fly domain-list-community dlc.dat (MIT), renamed, data unchanged. " +
        m.geoSite.url,
      "IP Geolocation by DB-IP (https://db-ip.com/), IP to Country Lite and IP to ASN Lite.",
      "CC BY 4.0 https://creativecommons.org/licenses/by/4.0/ . Uncompressed and renamed, data unchanged.",
      m.geoIP.url,
      m.asn.url,
      "",
    ].join("\n"),
  );
  return m;
}

if (
  process.argv[1] &&
  pathToFileURL(resolve(process.argv[1])).href === import.meta.url
) {
  try {
    await prepareSnapshot(resolve(process.argv[2]));
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
