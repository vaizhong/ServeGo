import type { Audit, Server } from "./models";

const actionLabels: Record<string, string> = {
  "asset.created": "创建服务器",
  "asset.updated": "更新服务器",
  "credential.saved": "保存凭据",
  "credential.revealed": "读取凭据",
  "credential.deleted": "删除凭据",
  "payment.created": "登记付款",
  "session.login": "管理员登录",
  "backup.exported": "导出加密备份",
  "notification.updated": "更新通知配置",
  "key.rotated": "更换凭据密钥",
};
export function auditActionLabel(action: string) {
  return actionLabels[action] || action;
}
export function auditRows(
  entries: Audit[],
  servers: Pick<Server, "id" | "name">[],
  query: string,
  action: string,
) {
  const names = new Map(servers.map((server) => [server.id, server.name]));
  const term = query.trim().toLowerCase();
  return entries.map((entry) => {
    const serverName = names.get(entry.object_id);
    const objectLabel = serverName || (!entry.object_id ? "系统" :
      `${entry.action.startsWith("credential.") ? "凭据" : "对象"} · ${entry.object_id.slice(0, 8)}`);
    return {
      ...entry,
      actionLabel: auditActionLabel(entry.action),
      objectLabel,
      serverId: serverName !== undefined ? entry.object_id : undefined,
    };
  }).filter((entry) => (!action || entry.action === action) &&
    (!term || `${entry.actionLabel} ${entry.objectLabel} ${entry.action} ${entry.object_id}`.toLowerCase().includes(term)),
  );
}
