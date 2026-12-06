export function percentOf(percent: number, value: number): number {
  return (percent * value) / 100 + 0;
}

export function whatPercent(part: number, whole: number): number | null {
  if (whole === 0) return null;
  return (part * 100) / whole + 0;
}

export function percentChange(from: number, to: number): number | null {
  if (from === 0) return null;
  return ((to - from) * 100) / Math.abs(from) + 0;
}
