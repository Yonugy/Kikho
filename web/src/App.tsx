import { useEffect } from "react";
import { Navigate, Route, Routes, useLocation, useParams } from "react-router-dom";
import Dashboard from "./components/Dashboard";
import RequireAuth from "./components/RequireAuth";
import LoginRoute from "./components/LoginRoute";
import PublicProfilePage from "./components/PublicProfilePage";
import ForgotPasswordPage from "./components/ForgotPasswordPage";
import ResetPasswordPage from "./components/ResetPasswordPage";
import VerifyEmailPage from "./components/VerifyEmailPage";
import ConfirmEmailChangePage from "./components/ConfirmEmailChangePage";
import LandingPage from "./components/LandingPage";
import FeaturesPage from "./components/FeaturesPage";
import DownloadPage from "./components/DownloadPage";
import HelpCenterPage from "./components/help/HelpCenterPage";
import HelpArticlePage from "./components/help/HelpArticlePage";
import { PrivacyPage, TermsPage } from "./components/legal/LegalPage";
import GlobalClickSound from "./components/GlobalClickSound";

// Routing phase 2 (2026-09-13): "/" is now the real landing page, not
// phase 1's RootRedirect placeholder -- it renders for every visitor,
// signed in or not, per direct decision (LandingPage itself shows a
// "go to your dashboard" link when signed in, rather than the page
// redirecting the visitor away). /features and /download are new public
// pages alongside it, all three sharing PublicNav.
//
// /login, /u/:username, and /app are unchanged from phase 1: LoginRoute
// still wraps Login.tsx with navigation, RequireAuth still guards /app,
// and PublicProfilePage still takes its username from a real route param.
//
// Vite's SPA history-fallback (appType: "spa", both `npm run dev` and
// `vite preview`) still serves this same index.html for a hard refresh
// on any of these paths.
export default function App() {
  return (
    <>
      <ScrollToTop />
      {/* Mounted once, outside Routes, so it's present on every page
          including Login and the signed-in Dashboard -- see
          GlobalClickSound.tsx for the scope/dedupe reasoning. */}
      <GlobalClickSound />
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/features" element={<FeaturesPage />} />
        <Route path="/download" element={<DownloadPage />} />
        {/* Help Center (2026-11). Articles live in content/help/articles. */}
        <Route path="/help" element={<HelpCenterPage />} />
        <Route path="/help/:slug" element={<HelpArticlePage />} />
        <Route path="/privacy" element={<PrivacyPage />} />
        <Route path="/terms" element={<TermsPage />} />
        <Route path="/login" element={<LoginRoute />} />
        {/* Account pages (2026-11). All four work with nobody signed in:
            the last three are opened from an emailed link, often on a
            different device from the one that is signed in. */}
        <Route path="/forgot-password" element={<ForgotPasswordPage />} />
        <Route path="/reset-password" element={<ResetPasswordPage />} />
        <Route path="/verify-email" element={<VerifyEmailPage />} />
        <Route path="/confirm-email-change" element={<ConfirmEmailChangePage />} />
        <Route path="/u/:username" element={<PublicProfileRoute />} />
        <Route
          path="/app"
          element={
            <RequireAuth>
              <Dashboard />
            </RequireAuth>
          }
        />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </>
  );
}

// Moving between routes in this single-page app swaps components without a
// real page load, so the browser keeps the old scroll position (clicking
// Features or Download from the footer left you at the bottom of the new
// page). Jump back to the top whenever the path changes.
// A link with a #hash (such as /help#cat-troubleshooting from an article's
// breadcrumb) jumps to that element instead of the top of the page.
function ScrollToTop() {
  const { pathname, hash } = useLocation();
  useEffect(() => {
    if (hash) {
      const target = document.getElementById(decodeURIComponent(hash.slice(1)));
      if (target) {
        target.scrollIntoView();
        return;
      }
    }
    window.scrollTo(0, 0);
  }, [pathname, hash]);
  return null;
}

// /u/:username is reachable with nobody signed in (see PublicProfilePage's
// own comment: that's the entire point of a public profile link), so it
// sits outside RequireAuth entirely, same as it always has.
function PublicProfileRoute() {
  const { username } = useParams<{ username: string }>();
  return <PublicProfilePage username={decodeURIComponent(username ?? "")} />;
}
