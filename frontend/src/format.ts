/**
 * Formats an API result for display. Rounds to 12 significant digits to hide
 * binary floating-point noise (0.1 + 0.2 = 0.30000000000000004 → "0.3"),
 * then lets Number → string drop trailing zeros.
 */
export function formatResult(value: number): string {
  return String(Number(value.toPrecision(12)))
}
