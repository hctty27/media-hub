import { createApp } from "vue";
import App from "./App.vue";
import { router } from "./router";
import "./styles/main.css";
import "./styles/brand.css";

createApp(App).use(router).mount("#app");
