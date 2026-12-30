import { test } from "node:test";
import assert from "node:assert/strict";
import { readLocation, settingsSections } from "../src/navigation.ts";

test("settings sections have direct locations for refresh and navigation history", () => {
  for (const section of settingsSections) {
    assert.deepEqual(readLocation(`#settings/${section.id}`), {
      view: "settings", settingsSection: section.id, reminderMonth: "", billingPeriod: "",
    });
  }
  assert.deepEqual(readLocation("#billing"), {
    view: "billing", settingsSection: "notifications", reminderMonth: "", billingPeriod: "",
  });
});
test("existing settings and asset locations keep their original defaults", () => {
  assert.deepEqual(readLocation("#settings"), {
    view: "settings", settingsSection: "notifications", reminderMonth: "", billingPeriod: "",
  });
  assert.equal(readLocation("#assets").view, "assets");
  assert.equal(readLocation("#settings/unknown").settingsSection, "notifications");
  assert.equal(readLocation("#unknown").view, "assets");
});

test("payment filters have distinct links for recorded years and months", () => {
  for (const period of ["2000", "2027-01", "2200-12"]) {
    assert.equal(readLocation("#billing/" + period).billingPeriod, period);
    assert.equal(readLocation("#billing/" + period).reminderMonth, "");
  }
  for (const hash of ["#billing/1999", "#billing/2201", "#billing/2027-13",
    "#billing/2026-03-01", "#billing/20xx", "#reminders/2027-01", "#settings/2027"]) {
    assert.equal(readLocation(hash).billingPeriod, "");
  }
});

test("renewal links keep a valid calendar month scoped to the reminders page", () => {
  for (const month of ["2000-01", "2027-09", "2200-12"]) {
    assert.equal(readLocation(`#reminders/${month}`).reminderMonth, month);
  }
  for (const hash of ["#reminders", "#reminders/2027-13", "#reminders/2027-00",
    "#reminders/1999-12", "#reminders/2201-01", "#reminders/2027-1",
    "#reminders/2027-01-01", "#settings/2027-01"]) {
    assert.equal(readLocation(hash).reminderMonth, "");
  }
});
