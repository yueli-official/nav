# 首页分类与搜索发布

发布 `catalog-discovery-20261127-1`，Web 源码提交 `0d42385`。[Nav 首页](https://nav.yuelili.com/)在搜索框下显示目录分类。首页与全局搜索读取同一份公开目录，支持按条目名称及关键词查找。

类型检查、31 项现有测试、隔离候选和公网桌面及手机验收通过。已验证首页进入「实用工具 → 文件与图像」、首页搜索「音乐解锁」、全局搜索 `NCM`，以及已有站群快捷入口。生产 Web 容器健康，25 项静态资源摘要与候选一致。API 沿用原运行实例，无数据库迁移。

发布回执位于 `/projects/yuelili.com/releases/nav/catalog-discovery-20261127-1/deployment-release.json`。回滚所需的旧 Compose 配置与原回执位于 `/projects/yuelili.com/backups/nav-catalog-discovery-20261127-1`。
