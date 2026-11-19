import { useEffect, useRef, useState } from "react";
import { useLocation } from "react-router-dom";
import { errorMessage } from "../api";

// The token of an emailed link sits after "#" (e.g.
// /reset-password#token=abc) so it is never sent to a server or kept in
// an access log. Returns "" when the link has none.
export function tokenFromHash(hash: string): string {
  const params = new URLSearchParams(hash.startsWith("#") ? hash.slice(1) : hash);
  return params.get("token") ?? "";
}

export type LinkActionState =
  | { phase: "working" }
  | { phase: "done" }
  | { phase: "no-token" }
  | { phase: "failed"; message: string };

// Shared by the pages an emailed link opens and that have nothing to ask
// the visitor (verify email, confirm email change): read the token after
// "#", send it once, report what happened.
//
// "Once" matters: these links are single use, so a second request with
// the same token is refused. React's StrictMode runs effects twice in
// development, hence the ref guard -- without it the page would show
// "link already used" a moment after succeeding.
export function useLinkAction(action: (token: string) => Promise<unknown>): LinkActionState {
  const location = useLocation();
  const token = tokenFromHash(location.hash);
  const [state, setState] = useState<LinkActionState>(token ? { phase: "working" } : { phase: "no-token" });
  const started = useRef(false);

  useEffect(() => {
    if (!token || started.current) return;
    started.current = true;
    action(token)
      .then(() => setState({ phase: "done" }))
      .catch((err) => setState({ phase: "failed", message: errorMessage(err) }));
    // `action` is deliberately left out: it must run once per page load,
    // not again whenever the caller re-creates the function.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token]);

  return state;
}
