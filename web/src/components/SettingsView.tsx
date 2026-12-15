import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage, fetchSettings, updateProfileVisibility, type ProfileVisibility } from "../api";
import AccountSettings from "./AccountSettings";
import ProfileLinkRow from "./ProfileLinkRow";
import { VISIBILITY_OPTIONS } from "../lib/profileVisibility";

// Who can see my profile (2026-12, was a single "make my profile public"
// checkbox). Three choices: everyone, friends only (new accounts) and
// only me. The profile link shows for every choice, since a private page
// still shows the username and join date and lets people send a friend
// request.
export default function SettingsView() {
  const queryClient = useQueryClient();

  const settingsQuery = useQuery({
    queryKey: ["settings"],
    queryFn: fetchSettings,
  });

  const visibilityMutation = useMutation({
    mutationFn: (next: ProfileVisibility) => updateProfileVisibility(next),
    onSuccess: (data) => {
      queryClient.setQueryData(["settings"], data);
    },
  });

  const settings = settingsQuery.data;
  // Tick the chosen option straight away while it saves.
  const chosen = visibilityMutation.isPending ? visibilityMutation.variables : settings?.profile_visibility;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 24, maxWidth: 480 }}>
      <h2 style={{ fontSize: 15, color: "var(--text-secondary)", fontWeight: 600, margin: 0 }}>
        Who can see my profile
      </h2>

      {settingsQuery.isLoading && <div style={{ color: "var(--text-muted)" }}>Loading...</div>}
      {settingsQuery.isError && <div style={{ color: "#e34948" }}>Couldn't load settings.</div>}

      {settings && (
        <div
          style={{
            background: "var(--surface-1)",
            border: "1px solid var(--border)",
            borderRadius: 10,
            padding: 20,
            display: "flex",
            flexDirection: "column",
            gap: 14,
          }}
        >
          <div role="radiogroup" aria-label="Who can see my profile" style={{ display: "flex", flexDirection: "column", gap: 12 }}>
            {VISIBILITY_OPTIONS.map((opt) => (
              <label key={opt.value} style={{ display: "flex", alignItems: "flex-start", gap: 10, cursor: "pointer" }}>
                <input
                  type="radio"
                  name="profile-visibility"
                  value={opt.value}
                  checked={chosen === opt.value}
                  disabled={visibilityMutation.isPending}
                  onChange={() => visibilityMutation.mutate(opt.value)}
                  style={{ marginTop: 3 }}
                />
                <span style={{ display: "flex", flexDirection: "column", gap: 2 }}>
                  <span style={{ fontSize: 14, color: "var(--text-primary)" }}>{opt.label}</span>
                  <span style={{ fontSize: 13, color: "var(--text-muted)", lineHeight: 1.5 }}>{opt.description}</span>
                </span>
              </label>
            ))}
          </div>
          <p style={{ margin: 0, fontSize: 13, color: "var(--text-muted)", lineHeight: 1.5 }}>
            Stats means your all-time totals (keystrokes, clicks, active
            minutes), your streaks and your last 90 days activity calendar.
            Your app-by-app or per-key breakdown is never shown.
          </p>
          {!settings.email_verified && settings.profile_visibility !== "only_me" && (
            <p style={{ margin: 0, fontSize: 13, color: "var(--text-secondary)", lineHeight: 1.5 }}>
              Until you verify your email, only you can see your stats.
            </p>
          )}

          <ProfileLinkRow username={settings.username} />
          <p style={{ margin: 0, fontSize: 12, color: "var(--text-muted)", lineHeight: 1.5 }}>
            Anyone with this link can send you a friend request.
          </p>

          {/* Shows the backend's own sentence when it has one, e.g.
              "Verify your email before letting others see your profile." */}
          {visibilityMutation.isError && (
            <div style={{ color: "#e34948", fontSize: 13 }}>
              {errorMessage(visibilityMutation.error, "Couldn't update this -- try again.")}
            </div>
          )}
        </div>
      )}

      {/* Email, password, devices and delete account (2026-11). */}
      {settings && <AccountSettings settings={settings} />}
    </div>
  );
}
