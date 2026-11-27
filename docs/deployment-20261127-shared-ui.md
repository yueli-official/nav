# Nav 共享 UI 发布

2026-11-27，[月离导航](https://nav.yuelili.com/)上线 `shared-ui-20261127-1`，Web 源码为 `b216828`。目录卡片采用润光，搜索框采用晶透，保留悬停聚光和聚焦光晕。主题分页、后台页面与设置、账号组件迁到新版共享入口。

冻结安装、依赖门禁、类型检查、Nav 31 项和 Identity Nuxt 66 项测试通过。候选与公网完成桌面、手机、搜索和分类跳转检查，25 项入口静态资源与制品相符。候选验证匿名后台进入中央登录，本地夹具覆盖主题分页以及后台保存、放弃和离开确认。

Web 实际镜像为 `sha256:d6868e267dd7b80a2067ff417e76190ccd2c6276134558151dbcb53d78ffe135`。API 沿用 `account-quota-20261127-50fcffe055`，数据库无迁移。

发布回执位于 `/projects/yuelili.com/releases/nav/shared-ui-20261127-1/deployment-release.json`，恢复入口位于 `/projects/yuelili.com/backups/nav-shared-ui-20261127-1`。
