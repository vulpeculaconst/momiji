import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { useRegisterSW } from "virtual:pwa-register/react";

export function PwaStatus() {
  const { t } = useTranslation("common");
  const [isOnline, setIsOnline] = useState<boolean>(() =>
    typeof navigator === "undefined" ? true : navigator.onLine,
  );

  const {
    needRefresh: [needRefresh],
    updateServiceWorker,
  } = useRegisterSW();

  useEffect(() => {
    const onOnline = () => setIsOnline(true);
    const onOffline = () => setIsOnline(false);
    window.addEventListener("online", onOnline);
    window.addEventListener("offline", onOffline);
    return () => {
      window.removeEventListener("online", onOnline);
      window.removeEventListener("offline", onOffline);
    };
  }, []);

  if (isOnline && !needRefresh) {
    return null;
  }

  return (
    <>
      {!isOnline && (
        <span className="badge" role="status">
          {t("pwa.offline_badge")}
        </span>
      )}
      {needRefresh && (
        <button
          type="button"
          className="btn btn-ghost"
          title={t("pwa.update_available")}
          aria-label={`${t("pwa.update_action")} — ${t("pwa.update_available")}`}
          onClick={() => void updateServiceWorker(true)}
        >
          {t("pwa.update_action")}
        </button>
      )}
    </>
  );
}
