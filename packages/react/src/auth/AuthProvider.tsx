import type { ApiError } from "@momiji/core/api";
import {
  type AuthSession,
  type AuthStatus,
  authKeys,
  isUnauthorizedError,
  type MeProfile,
  resolveAuthGate,
} from "@momiji/core/auth";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
} from "react";
import { useApiClient } from "../api/ApiClientProvider.js";
import { authStatusQueryOptions, clearUserQueries, meQueryOptions } from "./authQueries.js";

export interface AuthContextValue {
  status: AuthStatus | undefined;
  user: MeProfile | null;
  isLoading: boolean;
  bootstrapError: Error | null;
  canBrowseLexicon: boolean;
  logout: () => Promise<void>;
  applySession: (session: AuthSession) => Promise<void>;
  refreshAuth: () => Promise<void>;
  retryAuth: () => Promise<void>;
}

export interface AuthProviderProps {
  children: ReactNode;
  /** Optional callback invoked after logout finishes clearing session state. */
  onLogoutNavigate?: () => void;
  /** Optional subscription to global 401/403 API error events from the platform client. */
  subscribeAuthError?: (listener: (error: ApiError) => void) => () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({
  children,
  onLogoutNavigate,
  subscribeAuthError,
}: AuthProviderProps) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  const statusQuery = useQuery(authStatusQueryOptions(apiClient));

  const meQuery = useQuery(
    meQueryOptions(apiClient, {
      enabled: Boolean(statusQuery.data && !statusQuery.data.setupRequired),
    }),
  );

  const user = statusQuery.data?.setupRequired ? null : (meQuery.data ?? null);
  const hadSessionRef = useRef(false);
  hadSessionRef.current = user !== null;

  useEffect(() => {
    if (!subscribeAuthError) {
      return;
    }
    return subscribeAuthError((err) => {
      if (isUnauthorizedError(err)) {
        if (hadSessionRef.current) {
          hadSessionRef.current = false;
          clearUserQueries(queryClient);
          queryClient.setQueryData(authKeys.me, null);
        } else {
          queryClient.setQueryData(authKeys.me, null);
        }
        return;
      }
      if (err.status === 403 && err.code === "auth.password_change_required") {
        void queryClient.invalidateQueries({ queryKey: authKeys.me });
      }
    });
  }, [queryClient, subscribeAuthError]);

  const applySession = useCallback(
    async (session: AuthSession) => {
      clearUserQueries(queryClient);
      const now = new Date().toISOString();
      queryClient.setQueryData<AuthStatus>(authKeys.status, (prev) => ({
        setupRequired: false,
        registrationMode: prev?.registrationMode ?? "invite",
        publicLexiconRead: prev?.publicLexiconRead ?? false,
      }));
      queryClient.setQueryData<MeProfile>(authKeys.me, {
        id: session.user.id,
        username: session.user.username,
        displayName: session.user.displayName,
        email: session.user.email,
        globalRole: session.user.globalRole,
        mustChangePassword: session.user.mustChangePassword,
        capabilities: session.user.capabilities,
        createdAt: now,
        updatedAt: now,
      });
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: authKeys.status }),
        queryClient.invalidateQueries({ queryKey: authKeys.me }),
      ]);
    },
    [queryClient],
  );

  const refreshAuth = useCallback(async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: authKeys.status }),
      queryClient.invalidateQueries({ queryKey: authKeys.me }),
    ]);
  }, [queryClient]);

  const logout = useCallback(async () => {
    try {
      await apiClient.auth.logout();
    } catch (err) {
      if (!isUnauthorizedError(err)) {
        throw err;
      }
    } finally {
      hadSessionRef.current = false;
      clearUserQueries(queryClient);
      queryClient.setQueryData(authKeys.me, null);
      onLogoutNavigate?.();
    }
  }, [apiClient, onLogoutNavigate, queryClient]);

  const refetchStatus = statusQuery.refetch;
  const refetchMe = meQuery.refetch;
  const retryAuth = useCallback(async () => {
    const statusResult = await refetchStatus();
    if (statusResult.data && !statusResult.data.setupRequired) {
      await refetchMe();
    }
  }, [refetchMe, refetchStatus]);

  const status = statusQuery.data;
  const bootstrapError =
    statusQuery.error ?? (!status?.setupRequired ? (meQuery.error ?? null) : null);
  const isLoading =
    statusQuery.isPending ||
    (Boolean(status && !status.setupRequired) && meQuery.isPending && meQuery.data === undefined);

  const canBrowseLexicon =
    resolveAuthGate(status, user, { isLexiconPublicRoute: true }) === "ready";

  const value = useMemo<AuthContextValue>(
    () => ({
      status,
      user,
      isLoading,
      bootstrapError,
      canBrowseLexicon,
      logout,
      applySession,
      refreshAuth,
      retryAuth,
    }),
    [
      status,
      user,
      isLoading,
      bootstrapError,
      canBrowseLexicon,
      logout,
      applySession,
      refreshAuth,
      retryAuth,
    ],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return ctx;
}

/** Returns the active auth context when mounted inside `AuthProvider`, or `null` otherwise. */
export function useOptionalAuth(): AuthContextValue | null {
  return useContext(AuthContext);
}
