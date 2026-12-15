import { parseFragmentToken } from "@momiji/core/auth";
import { useEffect, useState } from "react";

/**
 * Reads an auth token from the URL hash fragment on mount and scrubs it from
 * browser history so ephemeral tokens are not leaked in referrer headers or logs.
 */
export function useFragmentToken(): {
  token: string;
  setToken: (value: string) => void;
  tokenScrubbed: boolean;
} {
  const [token, setToken] = useState(() =>
    typeof window !== "undefined" ? (parseFragmentToken(window.location.hash) ?? "") : "",
  );
  const [tokenScrubbed, setTokenScrubbed] = useState(false);

  useEffect(() => {
    if (typeof window === "undefined") {
      return;
    }
    const fromHash = parseFragmentToken(window.location.hash);
    if (fromHash) {
      setToken(fromHash);
      setTokenScrubbed(true);
      window.history.replaceState(
        window.history.state,
        "",
        `${window.location.pathname}${window.location.search}`,
      );
    }
  }, []);

  return { token, setToken, tokenScrubbed };
}
