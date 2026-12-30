import { isScheduleMonth } from "./renewalSchedule.ts";

export const settingsSections = [
  { id: "notifications", label: "通知" },
  { id: "backup", label: "数据备份" },
  { id: "security", label: "登录安全" },
  { id: "history", label: "操作记录" },
] as const;
export type SettingsSection = typeof settingsSections[number]["id"];
const views = ["assets", "billing", "reminders", "settings"] as const;

export function readLocation(hash: string) {
  const [path, section = ""] = hash.replace(/^#/, "").split("/");
  const view = views.find((item) => item === path) ?? "assets";
  const settingsSection = view === "settings"
    ? settingsSections.find((item) => item.id === section)?.id ?? "notifications"
    : "notifications";
  const reminderMonth = view === "reminders" && isScheduleMonth(section) ? section : "";
  const billingPeriod = view === "billing" && (isScheduleMonth(section) ||
    (section.length === 4 && isScheduleMonth(section + "-01"))) ? section : "";
  return { view, settingsSection, reminderMonth, billingPeriod };
}
