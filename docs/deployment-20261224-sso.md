# nav.yuelili.com 依赖与会话升级

2026-12-24 北京时间 22:02:28 完成 [生产切换](https://nav.yuelili.com/)。中央登录有效时，公开页可以无交互建立本站会话。账户凭据与本站会话仍分别保存。

## 制品和验证

- 产品提交 `39c75537eb9ea31fed82dba46c53ccc35891e37d`，Workspace `33b469b`。来源归档 SHA-256 为 `2120af1cf67057d1fab051b2ed8571d02f1f07abd72aee7cf4a2d563fdd06896`。
- Web 包 SHA-256 为 `b0e1d3881e275a15b62ce8a30f3da9c24ba937072657daa1811f36bc41347138`，配套 API 包 SHA-256 为 `fa4b500b0f61fe3fce97b167a6822e508766c5e9f6dc8794d3b199880fc7d1fb`。
- 安装 2m 37.4s，复用 667 个包，下载 0 个。隔离构建共 302.58 秒，本次交付文件共 5806656 字节，候选验证 9.67 秒，切换 18.14 秒。传输未单独计时。
- 冻结安装、依赖审计、类型检查、候选浏览器水合与资源核验通过。公网比对 8 个关键 JS 和 CSS 文件。匿名会话返回 200。实测无有效中央登录时静默授权返回原页，不循环跳转，更换提示后允许新尝试。

| 服务 | 动作 | 运行镜像 |
| --- | --- | --- |
| api | 原镜像复用 | `sha256:a0ee479c9d74ef03bbd6c168b53bbc212ee37624aa46a31c3006599f3dc9ebe1` |
| web | 更新 | `sha256:072a5ec415f9397ef0609741b20b9dbb59b452766a45742740b414b2c2f85be4` |

## 恢复入口

生产回执位于 `/projects/yuelili.com/.deploy/nav-navigation-20261124-1/deployment-release.json`。`/projects/yuelili.com/releases/nav/sso-deps-20261224/` 保存双端清单、运行时校验、上线复验与回收记录。`/projects/yuelili.com/backups/sso-deps-20261224/nav/` 保存切换前的配置和 `rebuild.json`。旧镜像已回收，恢复时按清单核对归档和基础镜像，重建并在隔离环境复验，只替换本次更新的服务。保留现有数据库。
