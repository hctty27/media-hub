import { createApp } from "vue";
import App from "./App.vue";
import { router } from "./router";
import "./styles/fonts.css";
import "./styles/main.css";
import "./styles/brand.css";
import "./styles/design-v2.css";

createApp(App).use(router).mount("#app");
