# nav.yuelili.com 共享前端更新

2026-12-25 北京时间 00:45:58 切换 [Web 服务](https://nav.yuelili.com/)。本次沿用后端运行镜像及数据库，无迁移。

## 发布证据

- 产品提交 `6f57d4a6500a10b63c2fa8d2bd68810273b3587b`，Foundation `a1df10bc8459b67750fae3ff66c1af5c991ad0b9`。Workspace 以 `77bf1cee9b8c` 为基础，发布时的固定版本保存在制品目录的 `repos.lock.yaml`，SHA-256 为 `3b9a60a3ea225518b7ec711f3768f52791b8d834b75844b45bdc1be995625b4e`。
- 源码归档 SHA-256 为 `d83f0421021ea14e249a2ba13721a52793708dcab24e5546a088f65bc195e2e4`，Web 归档为 `2467aca265e160f8451dbcb6aa548d9e9c79319912e42953cbc248d25e0e6778`，复用 API 制品为 `fa4b500b0f61fe3fce97b167a6822e508766c5e9f6dc8794d3b199880fc7d1fb`。
- 冻结安装 38.9 秒，复用 667 个包，下载 0 个包。隔离构建总计 140.76 秒。传输 5277445 字节用时 30.7 秒，远端已有 0 个相同文件。组装镜像 5.91 秒，候选校验 4.22 秒，切换 12.49 秒。
- 候选浏览器核验 34 个加载的脚本和样式。公网浏览器加载正常，服务端核对 8 个关键资源摘要。匿名会话接口返回 HTTP 200。未使用真实用户身份或执行交易。

| 服务 | 动作 | 运行镜像 |
| --- | --- | --- |
| api | 复用 | `sha256:a0ee479c9d74ef03bbd6c168b53bbc212ee37624aa46a31c3006599f3dc9ebe1` |
| web | 切换 | `sha256:c5788f100d67dbb72fc3805c819fab301a9bb1de20a8161d2e94d2b9f79deadc` |

## 恢复

线上回执为 `/projects/yuelili.com/.deploy/nav-navigation-20261124-1/deployment-release.json`。本次制品和验证证据保存在 `/projects/yuelili.com/releases/nav/foundation-20261225/`，配置备份与 `rebuild.json` 位于 `/projects/yuelili.com/backups/foundation-20261225/nav/`。已核实旧 Web 镜像不再被引用并回收。如需恢复，核对上一版 `sso-deps-20261224` 的 Web 制品、运行时和配置摘要，重建并在隔离环境验证，按原 Compose 入口仅切换 Web。
