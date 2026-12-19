import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { ArrowRight } from "lucide-react";
import { useAuth } from "../context/AuthContext.jsx";

const sample = [
  { text: "Tabs", pct: 58 },
  { text: "Spaces", pct: 31 },
  { text: "Whatever the linter says", pct: 11 },
];

export default function HomePage() {
  const { user } = useAuth();
  const navigate = useNavigate();
  const [value, setValue] = useState("");
  const [error, setError] = useState("");

  const join = (e) => {
    e.preventDefault();
    const m = value.match(/[a-f0-9]{24}/gi);
    if (!m) return setError("Paste a poll link or the 24-character poll ID.");
    navigate(`/poll/${m[m.length - 1]}`);
  };

  return (
    <div className="grid items-center gap-10 py-6 md:grid-cols-2 md:py-14">
      <section>
        <h1 className="text-5xl font-extrabold leading-[1.05] tracking-tight md:text-6xl">
          Ask the room. Watch the answers arrive.
        </h1>
        <p className="mt-5 max-w-md text-lg text-muted">
          Create a poll in under a minute, share a link or QR code, and see every vote land in real time.
        </p>
        <div className="mt-7 flex flex-wrap gap-3">
          <Link to={user ? "/create" : "/auth?mode=signup"} className="inline-flex items-center gap-2 rounded-xl bg-signal px-5 py-3 font-semibold text-white hover:bg-signal/90">
            {user ? "Create a poll" : "Start for free"} <ArrowRight size={18} />
          </Link>
          {user && <Link to="/dashboard" className="rounded-xl border border-line bg-white px-5 py-3 font-semibold hover:bg-card">My polls</Link>}
        </div>

        <form onSubmit={join} className="mt-10 max-w-md">
          <label htmlFor="join" className="mb-2 block text-sm font-semibold">Have a poll link? Join it</label>
          <div className="flex gap-2">
            <input
              id="join"
              value={value}
              onChange={(e) => { setValue(e.target.value); setError(""); }}
              placeholder="Poll link or ID"
              className="min-w-0 flex-1 rounded-xl border border-line bg-white px-4 py-3"
            />
            <button className="rounded-xl bg-ink px-5 py-3 font-semibold text-white hover:bg-ink/90">Join</button>
          </div>
          {error && <p className="mt-2 text-sm text-live" role="alert">{error}</p>}
        </form>
      </section>

      <section aria-label="Example poll" className="rounded-3xl border border-line bg-card p-6 shadow-sm">
        <div className="mb-4 flex items-center gap-2 text-sm font-medium text-muted">
          <span className="live-dot size-2.5 rounded-full bg-live" /> Live results
        </div>
        <h2 className="text-2xl font-bold">Tabs or spaces?</h2>
        <div className="mt-5 space-y-4">
          {sample.map((s, i) => (
            <div key={s.text}>
              <div className="mb-1.5 flex justify-between text-sm">
                <span className="font-medium">{s.text}</span>
                <strong className="tabular-nums">{s.pct}%</strong>
              </div>
              <div className="h-3 overflow-hidden rounded-full bg-line">
                <div className={`h-full rounded-full ${i === 0 ? "bg-signal" : "bg-ink/30"}`} style={{ width: `${s.pct}%` }} />
              </div>
            </div>
          ))}
        </div>
        <p className="mt-5 text-sm text-muted">Example poll with 142 votes</p>
      </section>
    </div>
  );
}
