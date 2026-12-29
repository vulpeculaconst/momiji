import { detectDeviceTimezone, shouldAutoSyncTimezone } from "@momiji/core/srs";
import { useEffect, useRef } from "react";
import { useSRSSettingsQuery, useUpdateSRSSettingsMutation } from "./useSRS.js";

/**
 * Performs a silent one-time device timezone sync for newly created accounts whose
 * SRS settings are still untouched defaults (`isDefault === true && timezone === "UTC"`).
 * Never overwrites a saved preference afterward, and attempts at most once per user.
 */
export function useAutoSyncSRSTimezone(userId: string | null | undefined, enabled = true): void {
  const isActive = Boolean(enabled && userId);
  const settingsQuery = useSRSSettingsQuery(isActive);
  const updateSettingsMutation = useUpdateSRSSettingsMutation();
  const attemptedUserIdRef = useRef<string | null>(null);

  useEffect(() => {
    if (!isActive || !userId || !settingsQuery.data) {
      return;
    }
    if (attemptedUserIdRef.current === userId) {
      return;
    }
    attemptedUserIdRef.current = userId;
    const detected = detectDeviceTimezone();
    if (shouldAutoSyncTimezone(settingsQuery.data, detected)) {
      updateSettingsMutation.mutate({ timezone: detected });
    }
  }, [isActive, settingsQuery.data, updateSettingsMutation, userId]);
}
