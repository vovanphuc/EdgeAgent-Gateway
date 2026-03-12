// Polling intervals (milliseconds)
export const POLL_DEVICES = 5000;
export const POLL_APPROVALS = 2000;
export const POLL_AUDIT = 10000;
export const POLL_HEALTH = 10000;

// Risk level colors
export const RISK_COLORS: Record<string, string> = {
  low: "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200",
  medium:
    "bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200",
  high: "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200",
};

// Device status colors
export const STATUS_COLORS: Record<string, string> = {
  online: "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200",
  offline: "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200",
  degraded:
    "bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200",
};
