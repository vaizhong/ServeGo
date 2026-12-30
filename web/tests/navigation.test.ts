import { test } from "node:test";
import assert from "node:assert/strict";
import { readLocation, settingsSections } from "../src/navigation.ts";

test("settings sections have direct locations for refresh and navigation history", () => {
  for (const section of settingsSections) {
    assert.deepEqual(readLocation(`#settings/${section.id}`), {
      view: "settings", settingsSection: section.id,
    });
  }
  assert.deepEqual(readLocation("#billing"), {
    view: "billing", settingsSection: "notifications",
  });
});
test("existing settings and asset locations keep their original defaults", () => {
  assert.deepEqual(readLocation("#settings"), {
    view: "settings", settingsSection: "notifications",
  });
  assert.equal(readLocation("#assets").view, "assets");
  assert.equal(readLocation("#settings/unknown").settingsSection, "notifications");
  assert.equal(readLocation("#unknown").view, "assets");
});
