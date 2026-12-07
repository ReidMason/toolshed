import { useState } from "react";

import { computeResult } from "@/tools/percentage-calculator/lib/format";
import { percentChange, percentOf, whatPercent } from "@/tools/percentage-calculator/lib/percentage";

function NumberField({ label, value, onChange }: { label: string; value: string; onChange: (value: string) => void }) {
  return (
    <label className="flex w-full flex-col gap-1 text-sm md:w-auto">
      <span className="text-slate-400">{label}</span>
      <input
        type="number"
        inputMode="decimal"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        className="min-h-11 w-full rounded border border-slate-700 bg-slate-900 px-2 py-1 text-slate-100 md:w-32"
      />
    </label>
  );
}

function Row({ children, result }: { children: React.ReactNode; result: string }) {
  return (
    <section className="flex flex-col gap-3 rounded-lg border border-slate-800 p-4 md:flex-row md:flex-wrap md:items-end">
      {children}
      <p className="text-xl md:ml-auto font-semibold" aria-live="polite">
        {result}
      </p>
    </section>
  );
}

export function PercentageCalculator() {
  const [ofPercent, setOfPercent] = useState("");
  const [ofValue, setOfValue] = useState("");
  const [part, setPart] = useState("");
  const [whole, setWhole] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");

  return (
    <div className="flex max-w-2xl flex-col gap-4">
      <Row result={computeResult([ofPercent, ofValue], percentOf)}>
        <NumberField label="Percent" value={ofPercent} onChange={setOfPercent} />
        <span className="md:pb-2">% of</span>
        <NumberField label="Value" value={ofValue} onChange={setOfValue} />
      </Row>
      <Row result={computeResult([part, whole], whatPercent)}>
        <NumberField label="Part" value={part} onChange={setPart} />
        <span className="md:pb-2">is what % of</span>
        <NumberField label="Whole" value={whole} onChange={setWhole} />
      </Row>
      <Row result={computeResult([from, to], percentChange)}>
        <NumberField label="From" value={from} onChange={setFrom} />
        <span className="md:pb-2">to</span>
        <NumberField label="To" value={to} onChange={setTo} />
        <span className="md:pb-2">change in %</span>
      </Row>
    </div>
  );
}
