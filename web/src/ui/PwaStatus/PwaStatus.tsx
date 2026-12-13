import { useRegisterSW } from "virtual:pwa-register/react";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";

const SW_UPDATE_THROTTLE_MS = 15 * 60 * 1000;

export function PwaStatus() {
  const { t } = useTranslation("common");
  const [isOnline, setIsOnline] = useState<boolean>(() =>
    typeof navigator === "undefined" ? true : navigator.onLine,
  );
  const registrationRef = useRef<ServiceWorkerRegistration | null>(null);
  const lastUpdateCheckRef = useRef<number>(0);

  const {
    needRefresh: [needRefresh],
    updateServiceWorker,
  } = useRegisterSW({
    onRegisteredSW(_swUrl, registration) {
      if (registration) {
        registrationRef.current = registration;
        lastUpdateCheckRef.current = Date.now();
      }
    },
  });

  useEffect(() => {
    const checkForUpdate = (force: boolean) => {
      const registration = registrationRef.current;
      if (!registration) {
        return;
      }
      const now = Date.now();
      if (!force && now - lastUpdateCheckRef.current < SW_UPDATE_THROTTLE_MS) {
        return;
      }
      lastUpdateCheckRef.current = now;
      void registration.update().catch(() => {});
    };

    const onOnline = () => {
      setIsOnline(true);
      checkForUpdate(true);
    };
    const onOffline = () => setIsOnline(false);
    const onVisibilityChange = () => {
      if (document.visibilityState === "visible") {
        checkForUpdate(false);
      }
    };

    window.addEventListener("online", onOnline);
    window.addEventListener("offline", onOffline);
    document.addEventListener("visibilitychange", onVisibilityChange);
    return () => {
      window.removeEventListener("online", onOnline);
      window.removeEventListener("offline", onOffline);
      document.removeEventListener("visibilitychange", onVisibilityChange);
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
