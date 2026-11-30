# 自动发布

推送 `v*` 标签即触发 [Release 工作流](../.github/workflows/release.yml)，构建 macOS、Windows、Linux 三个平台的安装包与自动更新清单，先上传到一个**草稿 Release**；三个平台全部构建成功后，`publish` 任务自动把草稿转正，已安装的旧版本即可收到更新。

## 发布步骤

1. 修改 `mygo.json` 的 `version`，例如 `0.1.0`。
2. 在 `CHANGELOG.md` 顶部新增 `## 0.1.0` 段落，列出本版变更。该段落会被完整用作 Release 说明，CI 要求内容非空。
3. 本地验证：

   ```bash
   go build ./...
   go test ./internal/...
   go tool mygo vet .
   go tool mygo build -platform windows/amd64   # 可选：确认打包正常
   ```

4. 提交并打标签，标签必须与版本号严格一致（`v` + `mygo.json` 的 `version`）：

   ```bash
   git add mygo.json CHANGELOG.md
   git commit -m "chore(release): prepare v0.1.0"
   git tag v0.1.0
   git push origin main
   git push origin v0.1.0
   ```

## CI 流水线

### draft-release

1. 校验 `GITHUB_REF_NAME == v + mygo.json.version`，不一致直接失败。
2. 用 `awk` 从 `CHANGELOG.md` 提取 `## <版本号>` 段落写入 Release 说明；段落为空则失败。
3. 若该标签还没有 Release，创建**草稿**（`gh release create --draft --verify-tag`）。

### build

三平台串行构建（`max-parallel: 1`），保证每次上传都能合并已有的 `SHA256SUMS`：

| 平台 | Runner | 构建目标 |
| --- | --- | --- |
| macOS | `macos-latest` | `darwin/arm64,darwin/amd64` |
| Windows | `ubuntu-latest`（安装 NSIS） | `windows/amd64,windows/arm64` |
| Linux | `ubuntu-latest` | `linux/amd64,linux/arm64` |

每个平台执行：

```bash
go tool mygo build -platform "<目标列表>" -upload
```

`-upload` 会把安装包、便携包、`update-*.json` 与 `SHA256SUMS` 上传到对应标签的 Release。更新清单使用 `MYGO_UPDATER_PRIVATE_KEY` 签名。

### publish

`build` 的三个平台全部成功后才运行，执行：

```bash
gh release edit "$GITHUB_REF_NAME" --draft=false
```

草稿随即转为正式 Release，运行中且版本较低的客户端才会检测到更新。任一平台构建失败时该任务不会执行，草稿保持未发布状态，便于检查失败原因后重跑。

## 手动验证构建

[Manual release build](../.github/workflows/manual-build.yml) 通过 `workflow_dispatch` 手动触发，不创建或上传 Release，只把产物保存为 Actions artifact（保留 7 天），适合发版前检查打包是否正常。它同样要求配置更新签名私钥，并会校验每个目标的 `update-*.json` 是否生成。

## 签名密钥

- 公钥固定在 `mygo.json` 的 `updates.publicKey`，私钥由 `go tool mygo keygen` 生成，**不要提交到仓库**。
- GitHub 仓库需配置 Secret `MYGO_UPDATER_PRIVATE_KEY`，内容为私钥文本。
- 本地注入私钥打包：

  ```bash
  MYGO_UPDATER_PRIVATE_KEY="$(cat "$APPDATA/mygo/update-keys/mygo-update.key")" \
    go tool mygo build -platform "windows/amd64,windows/arm64"
  ```

  不注入也能打包，但不会生成签名更新清单 `update-*.json`。
- 轮换密钥时，用 `keygen` 生成新的一对：私钥更新到 Secret，公钥写入 `mygo.json`。旧版本客户端无法验证新密钥，需要在更新说明中提示用户手动下载安装。

## 常见失败

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| `Check the version` 失败 | 标签与 `mygo.json` 版本不一致 | 修正版本号或重新打标签 |
| 取不到 Release 说明 | `CHANGELOG.md` 缺少对应 `## 版本号` 段落或为空 | 补写该段落后重新推标签 |
| 上传时缺少 `update-*.json` | 未配置 `MYGO_UPDATER_PRIVATE_KEY` | 在仓库 Secrets 中配置私钥 |
| 草稿里只有部分平台 | 某个平台构建失败 | 查看该 job 日志；修复后重跑，草稿不会自动发布 |
| 客户端收不到更新 | 发布未成功，或客户端已是同版本 | 确认 Release 已转正；确认客户端版本低于新版本 |
