# 发布清单（还差什么）

已完成：
- [x] 深度审计（网络出口/隧道/鉴权/默认权限/更新源）
- [x] 安全默认改造（授权目录、Agent 调度、AppleScript、更新源）
- [x] 换皮 GeminiBridge by Byman，LICENSE/NOTICE 原样保留
- [x] 中文 guide 向导命令
- [x] Windows amd64 + Linux amd64 编译
- [x] Linux 本机实测（/admin 控制台、MCP initialize）
- [x] 中文 README、推文文案（未发）

发布前还差：
- [ ] 可用的 GitHub 账号（Yeung 原账号曾被暂停，申诉状态待确认；不要违规注册新号绕过封禁）
- [ ] 建仓 gemini-bridge-byman，推代码，Release 附两个二进制 + SHA256 校验和
- [ ] 把更新源指向新仓库（LOCALMCP_UPDATE_REPO 或改 DefaultUpdateRepo），重新编译
- [ ] Windows 真机实测（Yeung 电脑：启动、隧道、Gemini 网页版接入、拍演示视频）
- [ ] macOS 版如需支持再交叉编译并实测（托盘/AppleScript 未验）
- [ ] 演示素材：Gemini 网页版操作本地电脑的截图/短视频（注意遮密钥）
- [ ] 推文过目后发布，评论区技术问题预备答疑
- [ ] 版本号定版（当前沿用上游 v0.2.40-go，建议本版 v0.1.0 起）
