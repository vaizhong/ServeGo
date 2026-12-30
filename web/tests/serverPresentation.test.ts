import { test } from "node:test";
import assert from "node:assert/strict";
import {
  monthlyCost,
  regionalCosts,
  serverNotes,
  webLink,
} from "../src/serverPresentation.ts";
import type { ServerInput } from "../src/models.ts";
const server = (
  region: string,
  currency: string,
  amount: number,
  period = "monthly",
) =>
  ({
    region,
    status: "active",
    billing: { currency, amount_minor: amount, period },
  }) as ServerInput;
test("monthly costs and region totals retain currency and exclude archived or missing prices", () => {
  const annual = server("美国", "USD", 12000, "yearly");
  assert.equal(monthlyCost(annual), 1000);
  assert.equal(monthlyCost(server("美国", "USD", 0)), undefined);
  const archived = {
    ...server("美国", "USD", 99999),
    status: "archived" as const,
  };
  assert.deepEqual(
    regionalCosts(
      [
        annual,
        server("美国", "USD", 500),
        server("日本", "USD", 1200),
        server("日本", "CNY", 6000),
        archived,
      ],
      "USD",
    ),
    [
      { label: "美国", amount: 1500, width: 100 },
      { label: "日本", amount: 1200, width: 80 },
    ],
  );
});
test("panel links support HTTP and HTTPS and leave other values as plain text", () => {
  assert.equal(webLink("https://panel.example.test:8443/path"), "https://panel.example.test:8443/path");
  assert.equal(webLink("http://10.0.0.2:8080"), "http://10.0.0.2:8080/");
  for (const value of ["javascript:alert(1)", "data:text/html,test", "1Panel", "not a url"])
    assert.equal(webLink(value), undefined);
});
test("structured provider information becomes rows while free-form notes remain intact", () => {
  assert.deepEqual(
    serverNotes(
      "公网带宽：5000 Mbps\n管理面板地址：https://panel.example.test:8443\n每周检查备份",
    ),
    {
      rows: [
        { label: "公网带宽", value: "5000 Mbps" },
        { label: "管理面板地址", value: "https://panel.example.test:8443" },
      ],
      text: "每周检查备份",
    },
  );
});
