import type { ApiError } from "@momiji/core/api";
import {
  type AuthSession,
  type AuthStatus,
  type MeProfile,
  resolveAuthGate,
} from "@momiji/core/auth";
import { type Query, type QueryClient, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
} from "react";
import { useNavigate } from "react-router";
import { apiClient, setAuthErrorListener } from "../../lib/api";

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

const AuthContext = createContext<AuthContextValue | null>(null);

export const AUTH_STATUS_QUERY_KEY = ["auth", "status"] as const;
export const ME_QUERY_KEY = ["me"] as const;

function isClearableUserQuery(query: Query): boolean {
  const isAuthStatus =
    query.queryKey[0] === AUTH_STATUS_QUERY_KEY[0] &&
    query.queryKey[1] === AUTH_STATUS_QUERY_KEY[1];
  const isExactMe = query.queryKey.length === 1 && query.queryKey[0] === ME_QUERY_KEY[0];
  return !isAuthStatus && !isExactMe;
}

/** Cancels and removes cached user/session/admin queries while preserving `AUTH_STATUS_QUERY_KEY` and `ME_QUERY_KEY` observers. */
export function clearUserQueries(queryClient: QueryClient): void {
  void queryClient.cancelQueries({ predicate: isClearableUserQuery });
  queryClient.removeQueries({ predicate: isClearableUserQuery });
}

function isUnauthorizedError(err: unknown): err is ApiError {
  return (
    typeof err === "object" &&
    err !== null &&
    "status" in err &&
    "code" in err &&
    (err as { status: unknown }).status === 401 &&
    (err as { code: unknown }).code === "auth.unauthorized"
  );
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const statusQuery = useQuery({
    queryKey: AUTH_STATUS_QUERY_KEY,
    queryFn: ({ signal }) => apiClient.auth.status({ signal }),
    staleTime: 30_000,
    retry: false,
  });

  const meQuery = useQuery<MeProfile | null>({
    queryKey: ME_QUERY_KEY,
    enabled: Boolean(statusQuery.data && !statusQuery.data.setupRequired),
    retry: false,
    queryFn: async ({ signal }) => {
      try {
        return await apiClient.me.get({ signal });
      } catch (err) {
        if (isUnauthorizedError(err)) {
          return null;
        }
        throw err;
      }
    },
  });

  const user = statusQuery.data?.setupRequired ? null : (meQuery.data ?? null);
  const hadSessionRef = useRef(false);
  hadSessionRef.current = user !== null;

  useEffect(() => {
    setAuthErrorListener((err) => {
      if (err.status === 401 && err.code === "auth.unauthorized") {
        if (hadSessionRef.current) {
          hadSessionRef.current = false;
          clearUserQueries(queryClient);
          queryClient.setQueryData(ME_QUERY_KEY, null);
        } else {
          queryClient.setQueryData(ME_QUERY_KEY, null);
        }
        return;
      }
      if (err.status === 403 && err.code === "auth.password_change_required") {
        void queryClient.invalidateQueries({ queryKey: ME_QUERY_KEY });
      }
    });

    return () => {
      setAuthErrorListener(null);
    };
  }, [queryClient]);

  const applySession = useCallback(
    async (session: AuthSession) => {
      clearUserQueries(queryClient);
      const now = new Date().toISOString();
      queryClient.setQueryData<AuthStatus>(AUTH_STATUS_QUERY_KEY, (prev) => ({
        setupRequired: false,
        registrationMode: prev?.registrationMode ?? "invite",
        publicLexiconRead: prev?.publicLexiconRead ?? false,
      }));
      queryClient.setQueryData<MeProfile>(ME_QUERY_KEY, {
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
        queryClient.invalidateQueries({ queryKey: AUTH_STATUS_QUERY_KEY }),
        queryClient.invalidateQueries({ queryKey: ME_QUERY_KEY }),
      ]);
    },
    [queryClient],
  );

  const refreshAuth = useCallback(async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: AUTH_STATUS_QUERY_KEY }),
      queryClient.invalidateQueries({ queryKey: ME_QUERY_KEY }),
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
      queryClient.setQueryData(ME_QUERY_KEY, null);
      void navigate("/login", { replace: true });
    }
  }, [navigate, queryClient]);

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
