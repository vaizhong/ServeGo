import type { ServerInput } from "./models";
import { periods } from "./format.ts";

// Rebuild editable asset text from form values, never from the pasted credential-bearing source.
export function serverPasteText(server: ServerInput, amount: string): string {
  if (
    !server.name &&
    !server.ssh_host &&
    !server.provider &&
    !server.region &&
    !server.os &&
    !server.cpu &&
    !server.memory_mb &&
    !server.disk_gb &&
    !server.addresses.length &&
    !server.notes &&
    Number(amount) === 0 &&
    !server.billing.due_on &&
    !server.billing.expires_on &&
    !server.billing.auto_renew
  )
    return "";
  const rows: [string, string | number | undefined][] = [
    ["服务器名称", server.name],
    ["服务商", server.provider],
    ["地区", server.region],
    ["SSH主机", server.ssh_host],
    ["SSH用户", server.ssh_user],
    ["SSH端口", server.ssh_port],
    ["操作系统", server.os],
    ["CPU", server.cpu > 0 ? server.cpu : undefined],
    ["内存", server.memory_mb > 0 ? `${server.memory_mb} MB` : undefined],
    ["系统盘", server.disk_gb > 0 ? `${server.disk_gb} GB` : undefined],
    [
      "服务器价格",
      amount.trim() ? `${server.billing.currency} ${amount.trim()}` : undefined,
    ],
    [
      "付款周期",
      server.billing.period ? periods[server.billing.period].label : undefined,
    ],
    ["下次付款日", server.billing.due_on],
    ["实际到期日", server.billing.expires_on],
    ["自动续费", server.billing.auto_renew ? "已开启" : "已关闭"],
  ];
  for (const address of server.addresses)
    rows.push([
      address.value.includes(":") ? "IPv6地址" : "IPv4地址",
      address.value,
    ]);
  const text = rows
    .filter(([, value]) => value !== undefined && value !== "")
    .map(([label, value]) => `${label}：${value}`)
    .join("\n");
  const extras = server.notes
    .split(/\r?\n/)
    .filter((line) =>
      /^(?:付费方式|公网带宽|套餐流量|流量重置时间|服务商创建时间)：/.test(
        line,
      ),
    );
  return [text, ...extras].join("\n");
}
