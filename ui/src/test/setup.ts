import "@testing-library/jest-dom/vitest";
import { configure } from "@testing-library/react";
import { beforeEach } from "vitest";
import i18n from "../i18n";

// A hang guard only: a loaded machine must not fail a findBy or waitFor.
configure({ asyncUtilTimeout: 30_000 });

// jsdom's browser speaks en-US: the suites read German unless they switch,
// and no stored choice leaks from one test into the next.
beforeEach(async () => {
  localStorage.clear();
  await i18n.changeLanguage("de");
});
