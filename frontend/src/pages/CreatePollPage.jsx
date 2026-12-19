import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { Loader2, Plus, X } from "lucide-react";
import { api } from "../api/client.js";

export default function CreatePollPage() {
  const [question, setQuestion] = useState("");
  const [options, setOptions] = useState(["", ""]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const navigate = useNavigate();

  const setOpt = (i, v) => setOptions(options.map((o, idx) => (idx === i ? v : o)));

  const submit = async (e) => {
    e.preventDefault();
    const filled = options.map((o) => o.trim()).filter(Boolean);
    if (!question.trim()) return setError("Write the question you want to ask.");
    if (filled.length < 2) return setError("Add at least two options.");
    setError("");
    setBusy(true);
    try {
      const d = await api.createPoll({ question: question.trim(), options: filled });
      navigate("/dashboard", { state: { shareId: d.poll.id } });
    } catch (err) {
      setError(err.message);
      setBusy(false);
    }
  };

  return (
    <form onSubmit={submit} className="mx-auto max-w-xl rounded-3xl border border-line bg-card p-6 shadow-sm sm:p-8">
      <h1 className="text-3xl font-bold">Create a poll</h1>
      <label htmlFor="q" className="mb-1.5 mt-6 block text-sm font-semibold">Question</label>
      <input id="q" value={question} maxLength={200} onChange={(e) => setQuestion(e.target.value)} placeholder="What should we have for lunch?" className="w-full rounded-xl border border-line bg-white px-4 py-3" />

      <p className="mb-1.5 mt-6 text-sm font-semibold">Options <span className="font-normal text-muted">(2 to 10)</span></p>
      <div className="space-y-2">
        {options.map((o, i) => (
          <div key={i} className="flex gap-2">
            <input aria-label={`Option ${i + 1}`} value={o} maxLength={100} onChange={(e) => setOpt(i, e.target.value)} placeholder={`Option ${i + 1}`} className="min-w-0 flex-1 rounded-xl border border-line bg-white px-4 py-3" />
            <button type="button" disabled={options.length <= 2} onClick={() => setOptions(options.filter((_, idx) => idx !== i))} aria-label={`Remove option ${i + 1}`} className="rounded-xl border border-line px-3 text-muted hover:bg-paper disabled:opacity-30">
              <X size={18} />
            </button>
          </div>
        ))}
      </div>
      <button type="button" disabled={options.length >= 10} onClick={() => setOptions([...options, ""])} className="mt-3 inline-flex items-center gap-1.5 text-sm font-semibold text-signal disabled:opacity-40">
        <Plus size={16} /> Add option
      </button>

      {error && <p className="mt-5 rounded-lg bg-live/10 px-3 py-2 text-sm text-live" role="alert">{error}</p>}
      <button disabled={busy} className="mt-6 flex w-full items-center justify-center gap-2 rounded-xl bg-signal py-3 font-semibold text-white hover:bg-signal/90 disabled:opacity-60">
        {busy && <Loader2 size={18} className="animate-spin" />} Publish poll
      </button>
    </form>
  );
}
