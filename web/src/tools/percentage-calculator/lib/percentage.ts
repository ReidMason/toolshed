function withoutNegativeZero(value: number): number {
  return value + 0;
}

export function percentOf(percent: number, value: number): number {
  return withoutNegativeZero((percent * value) / 100);
}

export function whatPercent(part: number, whole: number): number | null {
  if (whole === 0) return null;
  return withoutNegativeZero((part * 100) / whole);
}

export function percentChange(from: number, to: number): number | null {
  if (from === 0) return null;
  return withoutNegativeZero(((to - from) * 100) / Math.abs(from));
}
