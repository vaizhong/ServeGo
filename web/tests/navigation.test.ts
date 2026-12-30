import { test } from "node:test";
import assert from "node:assert/strict";
import { readLocation, settingsSections } from "../src/navigation.ts";

test("settings sections have direct locations for refresh and navigation history", () => {
  for (const section of settingsSections) {
    assert.deepEqual(readLocation(`#settings/${section.id}`), {
      view: "settings", settingsSection: section.id, reminderMonth: "",
    });
  }
  assert.deepEqual(readLocation("#billing"), {
    view: "billing", settingsSection: "notifications", reminderMonth: "",
  });
});
test("existing settings and asset locations keep their original defaults", () => {
  assert.deepEqual(readLocation("#settings"), {
    view: "settings", settingsSection: "notifications", reminderMonth: "",
  });
  assert.equal(readLocation("#assets").view, "assets");
  assert.equal(readLocation("#settings/unknown").settingsSection, "notifications");
  assert.equal(readLocation("#unknown").view, "assets");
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
