import "./app.css";
import { mount } from "svelte";
import App from "./App.svelte";
import { localization } from "$lib/shared/i18n/localization.svelte";

const target = document.getElementById("app");
if (!target) throw new Error("Missing app root");
await localization.ready;
mount(App, { target });
