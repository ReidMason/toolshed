import { describe, expect, it } from "vitest";

import { computeResult, formatResult } from "./format";
import { percentOf, whatPercent } from "./percentage";

describe("formatResult", () => {
  it("shows Undefined for a null result", () => {
    expect(formatResult(null)).toBe("Undefined");
  });
  it("trims floating point noise to six decimals", () => {
    expect(formatResult(0.1 + 0.2)).toBe("0.3");
    expect(formatResult(1 / 3)).toBe("0.333333");
  });
  it("shows whole numbers without decimals", () => {
    expect(formatResult(30)).toBe("30");
  });
});

describe("computeResult", () => {
  it("is empty while any input is blank", () => {
    expect(computeResult(["20", ""], percentOf)).toBe("");
    expect(computeResult(["  ", "150"], percentOf)).toBe("");
  });
  it("formats the calculation", () => {
    expect(computeResult(["20", "150"], percentOf)).toBe("30");
  });
  it("shows Undefined when the calculation has no answer", () => {
    expect(computeResult(["5", "0"], whatPercent)).toBe("Undefined");
  });
});

describe("percentage results never show negative zero", () => {
  it("formats a zero percent of a negative value as 0", () => {
    expect(computeResult(["0", "-50"], percentOf)).toBe("0");
    expect(Object.is(percentOf(0, -50), 0)).toBe(true);
  });
});
