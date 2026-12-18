import { hasCapability, type MeProfile } from "@momiji/core/auth";

export function canPublishCollections(
  user: Pick<MeProfile, "capabilities"> | null | undefined,
): boolean {
  return hasCapability(user, "collections.publish");
}
