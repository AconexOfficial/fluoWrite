import type en from "./en.json";

declare module "i18next" {
  interface CustomTypeOptions {
    keySeparator: false;
    strictKeyChecks: true;
    resources: { translation: typeof en };
  }
}
