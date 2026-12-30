# 安全说明 · Security

## 私下报告

请勿在公开 Issue、PR、讨论或截图中披露尚未修复的安全问题。若本仓库的 GitHub **Security → Advisories** 提供 **Report a vulnerability**，请使用该私密入口。若入口尚未开放，请仅请求维护者启用[私密漏洞报告](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/configure-vulnerability-reporting/configure-for-a-repository)，不要在请求中提供技术细节。

私下报告请给出 `servego version`、部署方式、受影响功能、使用虚构数据的最小复现和影响。不要附上真实 IP、域名、管理员密码、初始化码、会话、Webhook、SSH 密钥、数据库、CSV、日历或备份。当前处于首版候选阶段，尚无长期支持分支。

Use the repository’s private **Security → Advisories → Report a vulnerability** form when available. If unavailable, ask the maintainer to enable private reporting without revealing the issue. Include the version, deployment model, impact and a minimal reproduction with synthetic data. Keep production details, credentials and exported files out of reports.

## 使用边界

- 设计目标是个人私网、单管理员。仅在本机开发时使用 `--dev-http`。长期部署请在受控私网内使用 HTTPS，并在网络入口配置多因素认证。请勿将应用直接暴露到公网。
- 管理员有权查看全部资产和账单。登录密码使用 Argon2id 处理。凭据和 Webhook 地址使用单独的密钥加密。服务器名称、地址、备注、付款等普通字段在数据库内可读。切勿把密码、令牌或私钥填到普通字段。
- 宿主机和运行中的应用可以访问解密密钥。请分别保管原始密钥、加密备份和备份密码，并在离线环境演练恢复。原始密钥遗失后不能恢复对应的凭据。
- 仅在明确启用后才发送外部续费提醒。接收方能看到服务器名称、日期和账期等信息，须自行信任该端点。试用模式禁止配置和测试外部通知。
- CSV 和 ICS 是明文。切勿将真实数据导入演示、测试或公开实例。试用数据库保存在进程内，下载到设备上的文件仍会保留。

部署、可信反向代理、备份恢复和密钥轮换见[维护手册](docs/deployment.md)。
