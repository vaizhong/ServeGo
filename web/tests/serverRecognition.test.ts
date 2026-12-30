import { test } from "node:test";
import assert from "node:assert/strict";
import { recognizeServer } from "../src/serverRecognition.ts";

test("console paste extracts configuration and expiry without monitoring data or credentials", () => {
  const input = `**fixture-lax-node**
地区
美国 LAX Lite
实例规格
1核 1024M 5G
运行状态
运行中
公网IP
svg203.0.113.27svg
到期时间
2027-05-04 10:33:11
CPU占用运行中
0%（1 核）
内存占用38%
391.56M / 1024M
流量使用0%
3.91GB / 1.65TB
服务器名称
fixture-lax-node
实例规格
1核1024M
SSD系统盘
5G
公网带宽
5000Mbps
套餐流量
1.65TB
重置流量
2027-01-06 10:33:11
[image](https://console.example/icon/RockyLinux.svg)
公网IPv4
svg203.0.113.27svg
公网IPv6
svg2001:db8:802:5b7b:7128:287f:10cc:f4a0svg
登录信息
root
svgfixture-password-never-persist`;
  const result = recognizeServer(input);
  assert.equal(result.fields.name, "fixture-lax-node");
  assert.equal(result.fields.region, "美国 LAX Lite");
  assert.equal(result.fields.cpu, 1);
  assert.equal(result.fields.memory_mb, 1024);
  assert.equal(result.fields.disk_gb, 5);
  assert.equal(result.fields.os, "Rocky Linux");
  assert.equal(result.fields.ssh_host, "203.0.113.27");
  assert.equal(result.fields.ssh_user, "root");
  assert.equal(result.fields.addresses?.length, 2);
  assert.equal(result.billing.expires_on, "2027-05-04");
  assert.equal(result.containsCredentials, true);
  assert.equal(JSON.stringify(result).includes("fixture-password"), false);
  assert.equal("billing" in result.fields, false);
  assert.equal("notes" in result.fields, false);
});

test("explicit English fields support fractional RAM, IPv6 and SSH settings", () => {
  const result = recognizeServer(`Server name: worker-2
Provider: Example
Location: Tokyo
Specifications: 2 vCPU / 1.5 GB RAM / 25 GB SSD
OS: Debian 13
Public IPv6 address: 2001:db8::42
SSH user: ops
SSH port: 2222
Expires on: 2028/2/29 09:00`);
  assert.deepEqual(result.fields, {
    name: "worker-2",
    provider: "Example",
    region: "Tokyo",
    os: "Debian 13",
    cpu: 2,
    memory_mb: 1536,
    disk_gb: 25,
    ssh_host: "2001:db8::42",
    addresses: [{ label: "IPv6", value: "2001:db8::42" }],
    ssh_user: "ops",
    ssh_port: 2222,
  });
  assert.equal(result.billing.expires_on, "2028-02-29");
});

test("monitoring and traffic reset values do not become asset configuration or renewal dates", () => {
  const result = recognizeServer(
    `CPU占用\n0%（4 核）\n内存占用38%\n391.56M / 1024M\n流量使用\n3.91GB / 1.65TB\n重置流量\n2027-01-06 10:33:11`,
  );
  assert.deepEqual(result.fields, {});
  assert.equal(result.billing.expires_on, undefined);
});

test("invalid IPs and calendar dates are ignored while public IP is preferred", () => {
  const result = recognizeServer(
    `IP地址: 10.0.0.2\n公网IPv4: 203.0.113.45\n公网IPv6: 2001:db8::1\nIPv4: 999.300.1.2\n到期日期: 2027-02-30`,
  );
  assert.equal(result.fields.ssh_host, "203.0.113.45");
  assert.equal(result.fields.addresses?.length, 3);
  assert.equal(result.billing.expires_on, undefined);
});

test("fees after login information are retained with provider and structured extras", () => {
  const result = recognizeServer(`服务器名称
fixture-complete-node
地区
美国 LAX Lite
实例规格
1核 1024M 5G
公网IPv4
svg203.0.113.27svg
[image](https://akile.ai/icon/RockyLinux.svg)
公网带宽
5000Mbps
套餐流量 svg
1.65TB
重置流量
2027-01-06 10:33:11
登录信息
root
svgfixture-secret-do-not-import! svg
**费用信息**
付费方式
包年包月
服务器价格
**¥68.99**
自动续费 svg
创建时间
2026-05-06 10:33:11
到期时间
2027-05-04 10:33:11`);
  assert.equal(result.fields.provider, "Akile");
  assert.equal(result.billing.amount_minor, 6899);
  assert.equal(result.billing.currency, "CNY");
  assert.equal(result.billing.period, "");
  assert.equal(result.billing.auto_renew, undefined);
  assert.equal(result.billing.due_on, undefined);
  assert.equal(result.billing.expires_on, "2027-05-04");
  assert.deepEqual(result.extras, [
    { label: "付费方式", value: "包年包月" },
    { label: "公网带宽", value: "5000 Mbps" },
    { label: "套餐流量", value: "1.65 TB" },
    { label: "流量重置时间", value: "2027-01-06 10:33:11" },
    { label: "服务商创建时间", value: "2026-05-06 10:33:11" },
  ]);
  assert.equal(result.notices.length, 2);
  assert.equal(JSON.stringify(result).includes("fixture-secret"), false);
});

test("explicit prices, billing cycles, renewal switches and payment dates are recognized", () => {
  const result = recognizeServer(
    `Price: USD12.50/month\nAuto renewal: enabled\nNext payment date: 2027-02-03`,
  );
  assert.deepEqual(result.billing, {
    due_on: "2027-02-03",
    period: "monthly",
    amount_minor: 1250,
    currency: "USD",
    auto_renew: true,
  });
  const semiannual = recognizeServer(
    "服务器价格: €48.00\n付款周期: 半年付\n自动续费: 已关闭",
  );
  assert.equal(semiannual.billing.period, "semiannual");
  assert.equal(semiannual.billing.currency, "EUR");
  assert.equal(semiannual.billing.auto_renew, false);
});

test("ambiguous periods and currencies require confirmation instead of defaults", () => {
  const result = recognizeServer(
    "价格: $12.50\n付款周期: 月付/年付\n自动续费 svg",
  );
  assert.equal(result.billing.amount_minor, undefined);
  assert.equal(result.billing.currency, undefined);
  assert.equal(result.billing.period, "");
  assert.equal(result.billing.auto_renew, undefined);
  assert.ok(result.notices.some((notice) => notice.includes("币种")));
  assert.equal(
    recognizeServer("价格: JPY ¥12.50").billing.amount_minor,
    undefined,
  );
  assert.equal(
    recognizeServer("价格: CNY 68.99\n付款周期: 免费").billing.period,
    "",
  );
  assert.equal(
    recognizeServer(
      "[image](https://akile.ai.evil.example/icon)\n服务器名称: node-a",
    ).fields.provider,
    undefined,
  );
});

test("credentials never enter recognized fields, and multiple servers require separate pastes", () => {
  const result = recognizeServer(
    "密码: fixture-secret\n-----BEGIN OPENSSH PRIVATE KEY-----\nfixture-private-key",
  );
  assert.deepEqual(result.fields, {});
  assert.equal(result.containsCredentials, true);
  assert.equal(JSON.stringify(result).includes("fixture-secret"), false);
  assert.throws(
    () => recognizeServer("服务器名称: node-a\n服务器名称: node-b"),
    /一次粘贴一台/,
  );
  assert.deepEqual(
    recognizeServer(
      "密码: Debian\n-----BEGIN OPENSSH PRIVATE KEY-----\nUbuntu 22\n-----END OPENSSH PRIVATE KEY-----",
    ).fields,
    {},
  );
  assert.deepEqual(
    recognizeServer("登录信息\nroot\nWindows Server 2022").fields,
    { ssh_user: "root" },
  );
  assert.equal(recognizeServer("IPv4: 1234.1.2.3").fields.ssh_host, undefined);
});
