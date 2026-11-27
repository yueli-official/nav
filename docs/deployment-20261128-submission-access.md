# 导航投稿设置发布

各角色的投稿规则可在站点后台配置。生产继续开放登录用户投稿，游客投稿需在后台开启。滚动 24 小时额度为游客 1 次、登录用户 10 次、管理员 9999 次。

发布版本 `submission-access-20261128-a33d1742`，源码提交 `a33d17424b696576a857972cfa656f612422739f`。迁移状态为 `17 clean`，API 与 Web 健康，首页、投稿入口和 30 个前端资源回读通过。隔离数据库验证了三个身份的额度边界。手机和桌面保存操作使用本地测试身份验证。

生产制品与回执位于 `/projects/yuelili.com/.deploy/nav-submission-access-20261128-a33d1742`。切换前备份位于 `/projects/yuelili.com/backups/submission-access-20261128-a33d1742/nav/attempt-1795820198143695857`。
