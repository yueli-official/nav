# 2026-12-16 导航上线记录

在导航站或提交站点时可以直接反馈问题。快捷入口图标随站点目录更新。

## 发布版本

[生产入口](https://nav.yuelili.com/) · 批次 `feedback-20261216` · 提交 `902bb06b194aee06700475d142913b1d7c31c71e`

| 服务 | 操作 | 运行镜像 | 镜像 ID 前缀 | 制品 SHA-256 前缀 |
| --- | --- | --- | --- | --- |
| nav-web | 更新 | `yueli/nav-web:feedback-20261216` | `7a723093092a` | `60dd9a1efc43e96a` |
| nav-api | 复用 | `yueli/nav-api:atlas-20261214` | `e0a257554d50` | `db7d38e40ca8666d` |

项目 `nav-next` 使用 `/projects/yuelili.com/.deploy/nav-navigation-20261124-1/compose.production.yaml`。配套源码、完整制品摘要、运行身份和前一版记录保存在 `/projects/yuelili.com/.deploy/nav-navigation-20261124-1/deployment-release.json`。发布包位于 `/projects/yuelili.com/releases/nav/feedback-20261216/`。

## 核验

已在浏览器核对账号署名、匿名提交、类型切换和历史查询入口。通过 HTTPS 核对页面及关键 JS、CSS 摘要，确认反馈配置来自本站，拒绝跨站请求和未登录的账号访问。提交、回查、回复与补充使用隔离库。生产未提交测试来信。未执行数据库迁移。原 API 镜像与制品摘要均匹配，就绪探测通过，容器未重建。

本次更新 `nav-next` 正式入口，端口 9004 的旧站未动。

冻结依赖安装 32.49 秒，复用 741 个包，下载 0 个。Web 构建 66.8 秒。上传 3,174,400 字节，用时 8.27 秒。候选检查 4.29 秒。nav-web 切换 2.51 秒。

## 恢复

已保存并校验原有配置。恢复材料在 `/projects/yuelili.com/backups/feedback-20261216/nav/`。按回执核对原版本，从原发布包重建所需镜像并恢复 `config.tgz` 中对应的配置。仅切换受影响的 `nav-web`，再核对健康和公网入口。保留已有查询码的回访入口和现有业务数据。不自动回退数据库。
