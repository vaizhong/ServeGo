import { test } from "node:test";
import assert from "node:assert/strict";
import { serverPasteText } from "../src/serverPasteText.ts";
import {
  editableAssetText,
  recognizeServer,
} from "../src/serverRecognition.ts";
import type { ServerInput } from "../src/models.ts";

const fixture: ServerInput = {
  name: "recall-fixture",
  provider: "Example",
  region: "Singapore",
  purpose: "app",
  os: "Debian 13",
  cpu: 2,
  memory_mb: 1536,
  disk_gb: 40,
  tags: ["production"],
  notes:
    "公网带宽：5000 Mbps\n服务商创建时间：2026-05-06 10:33:11\n密码: fixture-secret\nprivate key: fixture-key\n自定义运维备注",
  status: "active",
  ssh_host: "ssh.example.test",
  ssh_port: 2222,
  ssh_user: "ops",
  addresses: [
    { label: "IPv4", value: "203.0.113.7" },
    { label: "IPv6", value: "2001:db8::7" },
  ],
  billing: {
    currency: "CNY",
    amount_minor: 6899,
    period: "yearly",
    due_on: "2027-05-03",
    expires_on: "2027-05-04",
    auto_renew: false,
  },
};

test("reopened paste text retains saved fields, billing and metadata without raw credentials", () => {
  const text = serverPasteText(fixture, "68.99");
  const parsed = recognizeServer(text);
  assert.equal(parsed.fields.name, fixture.name);
  assert.equal(parsed.fields.ssh_host, fixture.ssh_host);
  assert.equal(parsed.fields.memory_mb, 1536);
  assert.equal(parsed.fields.ssh_port, 2222);
  assert.deepEqual(parsed.fields.addresses, fixture.addresses);
  assert.deepEqual(parsed.billing, fixture.billing);
  assert.ok(
    parsed.extras.some(
      (item) =>
        item.label === "服务商创建时间" && item.value === "2026-05-06 10:33:11",
    ),
  );
  assert.equal(text.includes("fixture-secret"), false);
  assert.equal(text.includes("fixture-key"), false);
});

test("unsaved form amounts and unresolved periods survive reopening without invented defaults", () => {
  const draft = structuredClone(fixture);
  draft.billing.period = "";
  const parsed = recognizeServer(serverPasteText(draft, "79.50"));
  assert.equal(parsed.billing.amount_minor, 7950);
  assert.equal(parsed.billing.currency, "CNY");
  assert.equal(parsed.billing.period, "");
  assert.equal(parsed.billing.auto_renew, false);
  const empty = {
    ...draft,
    name: "",
    provider: "",
    region: "",
    ssh_host: "",
    os: "",
    cpu: 0,
    memory_mb: 0,
    disk_gb: 0,
    addresses: [],
    notes: "",
    billing: {
      ...draft.billing,
      amount_minor: 0,
      due_on: "",
      expires_on: "",
      auto_renew: false,
    },
  };
  assert.equal(serverPasteText(empty, "0.00"), "");
  assert.equal(
    recognizeServer(serverPasteText(empty, "79.50")).billing.amount_minor,
    7950,
  );
});

test("returning from preview keeps edited asset text while removing pasted credentials", () => {
  const source =
    "服务器名称: edited-name\n登录信息\nroot\nfixture-password\n费用信息\n服务器价格: CNY 79.50\n付款周期: 年付";
  const editable = editableAssetText(source);
  assert.equal(editable.includes("fixture-password"), false);
  assert.ok(editable.includes("edited-name"));
  assert.deepEqual(recognizeServer(editable).billing, {
    period: "yearly",
    amount_minor: 7950,
    currency: "CNY",
  });
  assert.equal(
    recognizeServer(serverPasteText(fixture, "-1.00")).billing.amount_minor,
    undefined,
  );
});
