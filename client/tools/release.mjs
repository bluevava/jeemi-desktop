import {
  copyFileSync,
  cpSync,
  mkdtempSync,
  rmSync,
  existsSync,
  mkdirSync,
  readFileSync,
  readdirSync,
  writeFileSync,
} from "node:fs";
import { join, resolve, win32 } from "node:path";
import { pathToFileURL } from "node:url";
import {
  metadata,
  platforms,
  records,
  releaseNotes,
  repositoryDirectory,
  run,
  sha256,
  targetFor,
  writeActionsMetadata,
} from "./release-common.mjs";

import { copyPayload, hash, validateSnapshot } from "./offline-snapshot.mjs";
import { signMacApp } from "./macos-package.mjs";

export function archiveName(version, target, full = false) {
  return (
    "Jeemi-v" +
    version +
    "-" +
    target.directory +
    (full ? "-Full" : "") +
    (target.platform === "linux" ? ".tar.gz" : ".zip")
  );
}

export function releaseDescription(changelog, version, coreVersion) {
  const notes = releaseNotes(changelog, version);
  const releases = "https://github.com/bluevava/jeemi-desktop/releases";
  const downloads = `${releases}/download/v${version}`;
  const rows = (full) =>
    [
      { platform: "windows", color: "0078D4", labels: ["x64", "ARM64"] },
      {
        platform: "macos",
        color: "8E44AD",
        labels: ["Intel x64", "Apple Silicon"],
      },
      { platform: "linux", color: "E95420", labels: ["x64", "ARM64"] },
    ].map(({ platform, color, labels }) => {
      const links = ["amd64", "arm64"].map((architecture, index) => {
        const target = targetFor(platform, architecture);
        const name = archiveName(version, target, full);
        const format = platform === "linux" ? "tar.gz" : "ZIP";
        const label = labels[index];
        const badge = `https://img.shields.io/badge/${format}-${encodeURIComponent(label)}-${color}?style=flat-square`;
        return `[![${target.label} ${format} ${label}](${badge})](${downloads}/${name})`;
      });
      return `| ${platforms[platform].label} | ${links.join(" | ")} |`;
    });
  return [
    `### 下载 · v${version}`,
    "",
    "**首次安装推荐完整包**，内含本机架构的官方 mihomo、GeoSite、GeoIP 和 ASN。请完整解压，首次初始化无需联网下载这些文件。",
    "",
    "| 平台 | x64（amd64） | ARM64 |",
    "| --- | --- | --- |",
    ...rows(true),
    "",
    "<details><summary>精简包 · 已安装用户及自动更新</summary>",
    "",
    "| 平台 | x64（amd64） | ARM64 |",
    "| --- | --- | --- |",
    ...rows(false),
    "",
    "</details>",
    "",
    "x64（amd64）适用于 Intel / AMD 64 位电脑；Apple Silicon Mac 请选择 ARM64。Windows / Linux ARM 设备也请选择 ARM64。",
    "",
    `[SHA-256 校验和](${downloads}/SHA256SUMS) · [最新版本](${releases}/latest) · [历史版本](${releases})`,
    "",
    ...(coreVersion
      ? [
          "完整包中的 [mihomo " +
            coreVersion +
            " 对应源码和构建脚本](https://github.com/MetaCubeX/mihomo/tree/" +
            coreVersion +
            ")（GPLv3）可在线获取。地理数据来自 [V2Fly GeoSite](https://github.com/v2fly/domain-list-community)（MIT）和 [DB-IP Lite](https://db-ip.com/)（[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)）。来源和校验信息见包内 JeemiOffline 目录。",
          "",
        ]
      : []),
    notes.trimEnd(),
    "",
    "### 下载说明",
    "",
    "Windows/Linux 压缩包内包含 Jeemi 与配套 jeemi-authorizer，请共同保留。macOS 使用 ad-hoc 签名与固定 CDHash 授权助手，未经 Apple 公证；首次安装或更新助手需要管理员授权。",
    "",
  ].join("\n");
}

export function archiveCommand(target, source, archive, env = process.env) {
  if (target.platform === "macos")
    return {
      command: "/usr/bin/ditto",
      args: ["-c", "-k", "--sequesterRsrc", "--keepParent", source, archive],
    };
  if (target.platform === "windows") {
    const systemRoot = env.SystemRoot || env.WINDIR;
    if (!systemRoot || !win32.isAbsolute(systemRoot))
      throw new Error("无法定位 Windows 系统目录，不能使用系统 ZIP 归档工具。");
    // Git Bash can put GNU tar ahead of Windows bsdtar in PATH. GNU tar
    // interprets drive-letter archive paths as remote hosts and cannot
    // create ZIP files, so resolve the Windows implementation explicitly.
    return {
      command: win32.join(systemRoot, "System32", "tar.exe"),
      args: ["-acf", archive, "-C", win32.dirname(source), target.directory],
    };
  }
  return {
    command: "tar",
    args: ["-czf", archive, "-C", join(source, ".."), target.directory],
  };
}

export function pack(platform, architecture, execute = run, snapshot) {
  const target = targetFor(platform, architecture);
  const info = metadata();
  if (process.platform !== target.host)
    throw new Error("归档必须在构建宿主完成。");
  const source = join(repositoryDirectory, "Bin/jeemi", target.directory);
  const output = join(repositoryDirectory, "Bin/github");
  mkdirSync(output, { recursive: true });
  packDirectory(source, target, info.version, output, false, execute);
  if (!snapshot) return;
  const stage = mkdtempSync(join(repositoryDirectory, "Bin/.full-"));
  try {
    const full = join(stage, target.directory);
    stageFull(source, full, target, snapshot, execute);
    packDirectory(full, target, info.version, output, true, execute);
  } finally {
    rmSync(stage, { recursive: true, force: true });
  }
}

export function stageFull(source, full, target, snapshot, execute = run) {
  const manifest = JSON.parse(
    readFileSync(join(source, "release.json"), "utf8"),
  );
  cpSync(source, full, { recursive: true, verbatimSymlinks: true });
  const payload = join(full, payloadDirectory(target));
  const offline = copyPayload(snapshot, target, payload);
  if (manifest.offlineDigest !== sha256(join(payload, "manifest.json")))
    throw new Error("构建和归档的离线快照不一致");
  if (target.platform === "macos")
    signMacApp(join(full, target.executable), execute);
  const files = records(full).filter(
    (f) => !["release.json", "SHA256SUMS"].includes(f.path),
  );
  writeFileSync(
    join(full, "release.json"),
    JSON.stringify({ ...manifest, files, offline }, null, 2) + "\n",
  );
  writeFileSync(join(full, "SHA256SUMS"), checksumsFor(records(full)));
}

export function payloadDirectory(target) {
  return target.platform === "macos"
    ? "Jeemi.app/Contents/Resources/JeemiOffline"
    : "JeemiOffline";
}

function checksumsFor(files) {
  return (
    files
      .filter((file) => file.path !== "SHA256SUMS")
      .map((file) => file.sha256 + "  " + file.path)
      .join("\n") + "\n"
  );
}

function packDirectory(source, target, version, output, full, execute) {
  const { platform, architecture } = target;
  const manifest = JSON.parse(
    readFileSync(join(source, "release.json"), "utf8"),
  );
  if (
    manifest.version !== version ||
    manifest.platform !== platform ||
    manifest.architecture !== architecture
  )
    throw new Error("产物清单与发布目标不一致。");
  const actual = new Map(records(source).map((file) => [file.path, file]));
  const expectedNames = new Set([
    ...manifest.files.map((file) => file.path),
    "release.json",
    "SHA256SUMS",
  ]);
  if (
    actual.size !== expectedNames.size ||
    [...actual.keys()].some((name) => !expectedNames.has(name))
  )
    throw new Error("产物目录包含清单外文件或缺少发布文件。");
  for (const file of manifest.files)
    if (
      actual.get(file.path)?.sha256 !== file.sha256 ||
      actual.get(file.path)?.size !== file.size
    )
      throw new Error("产物在构建后被修改：" + file.path);
  const checksumText = checksumsFor([...actual.values()]);
  if (readFileSync(join(source, "SHA256SUMS"), "utf8") !== checksumText)
    throw new Error("包内摘要清单与文件不一致。");
  const name = archiveName(version, target, full);
  const archive = join(output, name);
  if (existsSync(archive))
    throw new Error("归档文件已存在，请保留或移走后重新生成。");
  const command = archiveCommand(target, source, archive);
  execute(command.command, command.args);
  writeFileSync(archive + ".sha256", sha256(archive) + "  " + name + "\n");
  copyFileSync(join(source, "release.json"), archive + ".release.json");
  console.log("已归档：" + archive);
}

export function verifyArchives(directory, version) {
  const checksums = [];
  const expected = [];
  let snapshotKey, coreVersion;
  for (const platform of Object.keys(platforms))
    for (const arch of ["amd64", "arm64"]) {
      const target = targetFor(platform, arch);
      let pin;
      for (const full of [false, true]) {
        const name = archiveName(version, target, full);
        const path = join(directory, name);
        const checksum = sha256(path) + "  " + name;
        if (readFileSync(path + ".sha256", "utf8").trim() !== checksum)
          throw new Error("下载的构建产物摘要不一致：" + name);
        const manifest = JSON.parse(
          readFileSync(path + ".release.json", "utf8"),
        );
        if (
          manifest.version !== version ||
          manifest.platform !== platform ||
          manifest.architecture !== arch
        )
          throw new Error("构建清单目标不一致：" + name);
        if (
          platform === "macos" &&
          (manifest.macosNetworkHelper?.signing !== "ad-hoc" ||
            manifest.macosNetworkHelper?.notarized !== false)
        )
          throw new Error("macOS 签名声明不符合本次发布策略。");
        const prefix = payloadDirectory(target) + "/";
        if (!full) {
          pin = manifest.offlineDigest;
          if (
            !/^[a-f0-9]{64}$/.test(pin) ||
            manifest.offline ||
            manifest.files.some((f) => f.path.startsWith(prefix))
          )
            throw new Error("精简包内容不符合要求");
        } else {
          const m = manifest.offline;
          validateSnapshot(m, target);
          if (manifest.offlineDigest !== pin || hash(JSON.stringify(m)) !== pin)
            throw new Error("完整包离线清单不一致");
          for (const [file, asset] of [
            ["manifest.json", { sha256: pin }],
            [m.core.name, m.core],
            ["geoip.metadb", m.geoIP],
            ["GeoSite.dat", m.geoSite],
            ["ASN.mmdb", m.asn],
            ["NOTICE.txt"],
            ["LICENSE-mihomo.txt"],
            ["LICENSE-GeoSite.txt"],
          ]) {
            const record = manifest.files.find(
              (item) => item.path === prefix + file,
            );
            if (
              !record ||
              !record.size ||
              (asset &&
                (record.sha256 !== asset.sha256 ||
                  (asset.size && record.size !== asset.size)))
            )
              throw new Error("完整包离线文件缺失或不匹配 " + file);
          }
          const key = JSON.stringify([
            m.coreVersion,
            m.createdAt,
            m.geoIP,
            m.geoSite,
            m.asn,
          ]);
          if (snapshotKey && snapshotKey !== key)
            throw new Error("各平台的离线快照不一致");
          snapshotKey = key;
          coreVersion = m.coreVersion;
        }
        expected.push(name, name + ".sha256", name + ".release.json");
        checksums.push(checksum);
      }
    }
  const extra = readdirSync(directory).filter(
    (name) =>
      !expected.includes(name) &&
      !["SHA256SUMS", "release-notes.md"].includes(name),
  );
  if (extra.length)
    throw new Error("发布目录包含非预期文件：" + extra.join(", "));
  return { expected, coreVersion, checksums: checksums.join("\n") + "\n" };
}

export function prepareRelease(directory, tag) {
  const info = metadata(repositoryDirectory, tag);
  const result = verifyArchives(directory, info.version);
  writeFileSync(join(directory, "SHA256SUMS"), result.checksums);
  writeFileSync(
    join(directory, "release-notes.md"),
    releaseDescription(
      readFileSync(join(repositoryDirectory, "CHANGELOG.md"), "utf8"),
      info.version,
      result.coreVersion,
    ),
  );
  return result;
}

if (
  process.argv[1] &&
  pathToFileURL(resolve(process.argv[1])).href === import.meta.url
) {
  try {
    const [command, ...args] = process.argv.slice(2);
    if (command === "metadata")
      writeActionsMetadata(metadata(repositoryDirectory, args[0]));
    else if (command === "pack") pack(args[0], args[1], run, args[2]);
    else if (command === "prepare") prepareRelease(resolve(args[0]), args[1]);
    else
      throw new Error(
        "用法：release.mjs metadata [tag] | pack <platform> <arch> [snapshot] | prepare <directory> <tag>",
      );
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
