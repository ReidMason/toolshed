import { describe, expect, it } from "vitest";

import { percentChange, percentOf, whatPercent } from "./percentage";

describe("percentOf", () => {
  it("computes a percentage of a value", () => {
    expect(percentOf(20, 150)).toBe(30);
  });
  it("returns zero when the percentage is zero", () => {
    expect(percentOf(0, 150)).toBe(0);
  });
  it("returns zero when the value is zero", () => {
    expect(percentOf(20, 0)).toBe(0);
  });
  it("handles negative values", () => {
    expect(percentOf(-10, 50)).toBe(-5);
    expect(percentOf(10, -50)).toBe(-5);
    expect(percentOf(-10, -50)).toBe(5);
  });
});

describe("whatPercent", () => {
  it("computes what percent one value is of another", () => {
    expect(whatPercent(30, 150)).toBe(20);
  });
  it("returns zero when the part is zero", () => {
    expect(whatPercent(0, 150)).toBe(0);
  });
  it("is undefined when the whole is zero", () => {
    expect(whatPercent(5, 0)).toBeNull();
  });
  it("handles negative values", () => {
    expect(whatPercent(-30, 150)).toBe(-20);
    expect(whatPercent(30, -150)).toBe(-20);
  });
});

describe("percentChange", () => {
  it("computes an increase", () => {
    expect(percentChange(50, 75)).toBe(50);
  });
  it("computes a decrease", () => {
    expect(percentChange(200, 150)).toBe(-25);
  });
  it("is undefined when starting from zero", () => {
    expect(percentChange(0, 10)).toBeNull();
  });
  it("is zero when both values are zero-change", () => {
    expect(percentChange(10, 10)).toBe(0);
  });
  it("uses the magnitude of a negative starting value", () => {
    expect(percentChange(-50, -25)).toBe(50);
    expect(percentChange(-50, -75)).toBe(-50);
  });
});
