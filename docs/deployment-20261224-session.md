# 导航站会话升级上线记录

2026-12-24 北京时间 17:36:23 完成切换。[nav.yuelili.com](https://nav.yuelili.com)。

只切换现行 nav-next 项目。旧导航实例保持原样。使用现行编排目录的回执。

## 制品与验收

产品提交为 `b0f420dbaf8336570bc9b0e2800fd8855a541007`，Workspace 固定在 `c2e98b80a3a5`，Foundation Go 固定在 `a57e15ef258a`。源码归档 SHA-256 为 `d264671852e3e76d5245f8b558044c5f8a19f6022a19c47d7c23a6e4f17742e1`。

| 服务 | 生产镜像 | 镜像 ID 前 12 位 | 制品 SHA-256 前 16 位 | 组装耗时 |
| --- | --- | --- | --- | --- |
| nav-next-nav-api-1 | `yueli/nav-api:session-20261224` | `a0ee479c9d74` | `fa4b500b0f61fe3f` | 8.04 秒 |
| nav-next-nav-web-1 | `yueli/nav-web:session-20261224` | `689bca94c217` | `9e8fa5a05f45cba5` | 3.39 秒 |

已验证基础镜像、候选和在运行的镜像 ID，复查容器健康和重启次数。各组件网络内探测两个会话接口，未知会话均返回 `active=false` 且禁止缓存。用户令牌的退出、授权撤销和会话隔离使用独立测试环境验证，没有借用生产账号。

前端依赖基线为 `ebcde02bde9a519f44166a3306816bfaef3c358cca03404c8b6bd77189445b4a`。冻结安装用时 25.7s，复用 741 个包，下载 0 个。Web 构建流程耗时 102.42s。候选与公网均使用 Playwright 复查。公网落地路径为 `/`，比对了 8 个关键 JS 和 CSS 文件的摘要。

API 构建用时 13.281 秒。传输记录为 18,997,835 字节、45.09 秒。候选启动至验收耗时 19.63 秒，切换至源站复验耗时 18.45 秒，含等待时间。

## 恢复入口

没有新增待执行的迁移，未重跑初始化或迁移。对照上一版归档中的 38 份 SQL。

- 生产回执在 `/projects/yuelili.com/.deploy/nav-navigation-20261124-1/deployment-release.json`。
- 发布目录 `/projects/yuelili.com/releases/nav/session-20261224/` 保存来源、制品、完整摘要、候选校验、会话探测和生产复验结果。
- 恢复目录 `/projects/yuelili.com/backups/session-20261224/nav/` 保存原配置、完整读取过的数据库归档和 `rebuild.json`。

上一版运行镜像已经退役。需要恢复时，按重建索引核对旧归档、配套配置与基础镜像，在隔离环境复验后只替换对应服务。站群恢复次序见 [Identity 接入合同](../../identity/docs/consumer-integration.md)。保留当前数据库和上线后的新增数据。
