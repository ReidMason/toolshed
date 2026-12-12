export function firstUnreviewedNumber(
  bursts: { number: number; reviewed: boolean }[],
): number {
  return (bursts.find((burst) => !burst.reviewed) ?? bursts[0]).number;
}
