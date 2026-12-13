import "./styles/app.css";
import { QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { I18nextProvider } from "react-i18next";
import { BrowserRouter } from "react-router";
import { App } from "./App";
import { queryClient } from "./lib/api";
import { initWebI18n } from "./lib/i18n";
import { ToastProvider } from "./ui";

async function bootstrap() {
  const i18n = await initWebI18n();
  const rootEl = document.getElementById("root");
  if (!rootEl) {
    throw new Error("Missing #root mount element");
  }

  createRoot(rootEl).render(
    <StrictMode>
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={queryClient}>
          <BrowserRouter>
            <ToastProvider>
              <App />
            </ToastProvider>
          </BrowserRouter>
        </QueryClientProvider>
      </I18nextProvider>
    </StrictMode>,
  );
}

void bootstrap();
