export function formatResult(value: number | null): string {
  if (value === null) return "Undefined";
  return String(Number(value.toFixed(6)));
}

export function computeResult(inputs: [string, string], fn: (a: number, b: number) => number | null): string {
  if (inputs.some((input) => input.trim() === "")) return "";
  return formatResult(fn(Number(inputs[0]), Number(inputs[1])));
}
