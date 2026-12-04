// Self-declared age confirmation (not a legal age verification).
// Stored in localStorage with an expiry so a new tab or a later visit does not ask again immediately.
const KEY = "mp-age-consent";
const LEGACY_KEY = "frame-age-confirmed";
export const AGE_CONSENT_DAYS = 30;

export function hasAgeConsent(now = Date.now()): boolean {
  try {
    const raw = window.localStorage.getItem(KEY);
    if (raw) {
      const expires = Number(JSON.parse(raw)?.expires);
      if (Number.isFinite(expires) && expires > now) return true;
      window.localStorage.removeItem(KEY);
    }
  } catch { /* Fail closed if storage is unavailable or corrupt. */ }
  try {
    // Honour a confirmation made earlier in this browser session by the previous implementation.
    if (window.sessionStorage.getItem(LEGACY_KEY) === "yes") return true;
  } catch { /* Fail closed. */ }
  return false;
}

export function saveAgeConsent(now = Date.now()): void {
  try {
    window.localStorage.setItem(KEY, JSON.stringify({ expires: now + AGE_CONSENT_DAYS * 86400000 }));
  } catch {
    // Fall back to this session only when persistent storage is unavailable.
    try { window.sessionStorage.setItem(LEGACY_KEY, "yes"); } catch { /* Ask again next time. */ }
  }
}
