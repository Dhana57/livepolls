import { Check } from "lucide-react";

export default function PollResultBar({ option, total, leading, selected }) {
  const pct = total ? Math.round((option.votes / total) * 100) : 0;
  return (
    <div className="py-2">
      <div className="mb-1.5 flex items-baseline justify-between gap-3">
        <span className="flex items-center gap-2 font-medium">
          {option.text}
          {selected && (
            <span className="inline-flex items-center gap-1 rounded-full bg-signal-soft px-2 py-0.5 text-xs font-medium text-signal">
              <Check size={12} /> Your vote
            </span>
          )}
        </span>
        <span className="shrink-0 text-sm">
          <strong className="text-base font-bold tabular-nums">{pct}%</strong>
          <span className="ml-2 text-muted tabular-nums">{option.votes} {option.votes === 1 ? "vote" : "votes"}</span>
        </span>
      </div>
      <div className="h-3 overflow-hidden rounded-full bg-line" role="progressbar" aria-valuenow={pct} aria-valuemin={0} aria-valuemax={100} aria-label={option.text}>
        <div
          className={`h-full rounded-full transition-[width] duration-700 ease-out ${leading ? "bg-signal" : "bg-ink/30"}`}
          style={{ width: `${pct}%` }}
        />
      </div>
    </div>
  );
}
