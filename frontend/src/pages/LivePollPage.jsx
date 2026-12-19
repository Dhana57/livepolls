import { useCallback, useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { Loader2, Lock, Share2 } from "lucide-react";
import { api, useLivePoll } from "../api/client.js";
import PollResultBar from "../components/PollResultBar.jsx";
import ShareModal from "../components/ShareModal.jsx";

export default function LivePollPage() {
  const { id } = useParams();
  const [poll, setPoll] = useState(null);
  const [myVote, setMyVote] = useState("");
  const [isOwner, setIsOwner] = useState(false);
  const [selected, setSelected] = useState("");
  const [peek, setPeek] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [fatal, setFatal] = useState("");
  const [sharing, setSharing] = useState(false);

  useEffect(() => {
    api.getPoll(id).then((d) => {
      setPoll(d.poll);
      setMyVote(d.myVote);
      setIsOwner(d.isOwner);
    }).catch((e) => setFatal(e.status === 404 ? "This poll doesn't exist or was deleted." : e.message));
  }, [id]);

  const onMessage = useCallback((m) => {
    if (m.type === "deleted") return setFatal("This poll was deleted by its creator.");
    setPoll((p) => (p ? { ...p, options: m.options, totalVotes: m.totalVotes, active: m.active } : p));
  }, []);
  const connected = useLivePoll(id, onMessage);

  const submit = async () => {
    if (!selected) return setError("Choose an option first.");
    setBusy(true);
    setError("");
    try {
      const d = await api.vote(id, selected);
      setPoll(d.poll);
      setMyVote(d.myVote);
    } catch (e) {
      setError(e.message);
      if (e.status === 409) api.getPoll(id).then((d) => { setPoll(d.poll); setMyVote(d.myVote); });
    } finally {
      setBusy(false);
    }
  };

  if (fatal) return <div className="mx-auto max-w-xl rounded-2xl border border-line bg-card p-8 text-center"><p className="text-lg font-semibold">{fatal}</p><Link to="/" className="mt-3 inline-block text-signal underline">Back to home</Link></div>;
  if (!poll) return <p className="text-center text-muted">Loading poll…</p>;

  const showResults = Boolean(myVote) || !poll.active || isOwner || peek;
  const top = Math.max(...poll.options.map((o) => o.votes));

  return (
    <div className="mx-auto max-w-xl rounded-3xl border border-line bg-card p-6 shadow-sm sm:p-8">
      <div className="mb-4 flex items-center justify-between text-sm">
        <span className="inline-flex items-center gap-2 font-medium text-muted">
          <span className={`size-2.5 rounded-full ${connected ? "live-dot bg-live" : "bg-line"}`} />
          {connected ? "Live" : "Reconnecting…"}
        </span>
        <button onClick={() => setSharing(true)} className="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 font-medium text-signal hover:bg-signal-soft"><Share2 size={15} /> Share</button>
      </div>
      <h1 className="text-3xl font-bold leading-tight">{poll.question}</h1>
      {!poll.active && <p className="mt-3 inline-flex items-center gap-1.5 rounded-full bg-line px-3 py-1 text-sm font-medium text-muted"><Lock size={14} /> Voting is closed</p>}

      {showResults ? (
        <div className="mt-6" aria-live="polite">
          {poll.options.map((o) => <PollResultBar key={o.id} option={o} total={poll.totalVotes} leading={o.votes === top && top > 0} selected={o.id === myVote} />)}
          <p className="mt-4 text-sm text-muted"><span className="font-semibold tabular-nums text-ink">{poll.totalVotes}</span> total {poll.totalVotes === 1 ? "vote" : "votes"}</p>
          {peek && !myVote && poll.active && <button onClick={() => setPeek(false)} className="mt-3 text-sm font-semibold text-signal underline">Back to voting</button>}
        </div>
      ) : (
        <fieldset className="mt-6">
          <legend className="sr-only">Choose one option</legend>
          <div className="space-y-2">
            {poll.options.map((o) => (
              <label key={o.id} className={`flex cursor-pointer items-center gap-3 rounded-xl border px-4 py-3 font-medium ${selected === o.id ? "border-signal bg-signal-soft" : "border-line bg-white hover:bg-paper"}`}>
                <input type="radio" name="option" value={o.id} checked={selected === o.id} onChange={() => { setSelected(o.id); setError(""); }} className="size-4 accent-signal" />
                {o.text}
              </label>
            ))}
          </div>
          {error && <p className="mt-3 text-sm text-live" role="alert">{error}</p>}
          <button onClick={submit} disabled={busy} className="mt-5 flex w-full items-center justify-center gap-2 rounded-xl bg-signal py-3 font-semibold text-white hover:bg-signal/90 disabled:opacity-60">
            {busy && <Loader2 size={18} className="animate-spin" />} Cast vote
          </button>
          <button onClick={() => setPeek(true)} className="mt-3 w-full text-sm font-medium text-muted underline">Show results without voting</button>
        </fieldset>
      )}
      {sharing && <ShareModal pollId={poll.id} question={poll.question} onClose={() => setSharing(false)} />}
    </div>
  );
}
