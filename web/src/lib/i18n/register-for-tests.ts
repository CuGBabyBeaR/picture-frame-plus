// Vitest setup: the kiosk bundle loads the admin dictionary lazily, but tests assert
// against admin copy (validation messages, toasts) directly, so register it up front.
import './admin';
