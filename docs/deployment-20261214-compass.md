# 2026-12-14 导航站目录改版

[月离导航](https://nav.yuelili.com/) 聚焦网站目录。首页采用点线罗盘、置顶分类和主题索引，搜索结果可以切换卡片和列表。自营站点入口已先迁入[主站站点导航](https://www.yuelili.com/sites)。

## 发布与验收

批次 `compass-20261214`，Web 使用 `d151409`。API 复用 `atlas-20261214` 的原运行实例，数据库版本保持 19，未执行迁移。候选和生产均匹配 47 个资源摘要，桌面和手机均已验证搜索、键盘、主题索引、分类、列表与站点启动器。浏览器检查对统计写入做了拦截，另核对管理端当日汇总。

## 恢复

回执在 `/projects/yuelili.com/.deploy/nav-navigation-20261124-1/deployment-release.json`。源码、制品及验收记录在 `/projects/yuelili.com/releases/nav/compass-20261214/`，配套配置与前版回执在 `/projects/yuelili.com/backups/nav-compass-20261214/`。按 `restore-web.json` 核对归档、Dockerfile 和基础镜像，重建 `atlas-20261214` 前端，仅恢复 `nav-next` 下的 `nav-web`，复查健康、目录和静态资源。保留原 API 和数据库。
