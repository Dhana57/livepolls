import { useCallback, useEffect, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { ExternalLink, Lock, LockOpen, Plus, Share2, Trash2 } from "lucide-react";
import { api, useLivePoll } from "../api/client.js";
import ShareModal from "../components/ShareModal.jsx";

function PollCard({ poll, onShare, onChange, onDeleted }) {
  const [confirming, setConfirming] = useState(false);
  const [err, setErr] = useState("");

  // Live counts: update this card whenever a vote arrives.
  useLivePoll(poll.id, (m) => {
    if (m.type === "deleted") return onDeleted(poll.id);
    onChange({ ...poll, options: m.options, totalVotes: m.totalVotes, active: m.active });
  });

  const toggle = async () => {
    try { onChange((await api.toggle(poll.id)).poll); } catch (e) { setErr(e.message); }
  };
  const remove = async () => {
    try { await api.remove(poll.id); onDeleted(poll.id); } catch (e) { setErr(e.message); }
  };

  return (
    <li className="rounded-2xl border border-line bg-card p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <Link to={`/poll/${poll.id}`} className="text-lg font-bold hover:text-signal">{poll.question}</Link>
          <p className="mt-1 text-sm text-muted">
            <span className="font-semibold tabular-nums text-ink">{poll.totalVotes}</span> {poll.totalVotes === 1 ? "vote" : "votes"} in {poll.options.length} options
          </p>
        </div>
        <span className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-semibold ${poll.active ? "bg-signal-soft text-signal" : "bg-line text-muted"}`}>
          {poll.active && <span className="live-dot size-2 rounded-full bg-live" />}
          {poll.active ? "Open" : "Closed"}
        </span>
      </div>
      <div className="mt-4 flex flex-wrap gap-2 text-sm font-medium">
        <button onClick={toggle} className="inline-flex items-center gap-1.5 rounded-lg border border-line px-3 py-2 hover:bg-paper">
          {poll.active ? <Lock size={15} /> : <LockOpen size={15} />} {poll.active ? "Close poll" : "Reopen poll"}
        </button>
        <button onClick={() => onShare(poll)} className="inline-flex items-center gap-1.5 rounded-lg border border-line px-3 py-2 hover:bg-paper"><Share2 size={15} /> Share</button>
        <Link to={`/poll/${poll.id}`} className="inline-flex items-center gap-1.5 rounded-lg border border-line px-3 py-2 hover:bg-paper"><ExternalLink size={15} /> View live</Link>
        {confirming ? (
          <span className="inline-flex items-center gap-2 rounded-lg bg-live/10 px-3 py-2 text-live">
            Delete this poll and its votes?
            <button onClick={remove} className="font-bold underline">Delete</button>
            <button onClick={() => setConfirming(false)} className="underline">Cancel</button>
          </span>
        ) : (
          <button onClick={() => setConfirming(true)} className="inline-flex items-center gap-1.5 rounded-lg px-3 py-2 text-live hover:bg-live/10"><Trash2 size={15} /> Delete</button>
        )}
      </div>
      {err && <p className="mt-3 text-sm text-live" role="alert">{err}</p>}
    </li>
  );
}

export default function DashboardPage() {
  const [polls, setPolls] = useState(null);
  const [error, setError] = useState("");
  const [sharing, setSharing] = useState(null);
  const location = useLocation();
  const navigate = useNavigate();

  useEffect(() => {
    api.myPolls().then((d) => {
      setPolls(d.polls);
      const id = location.state?.shareId;
      if (id) {
        setSharing(d.polls.find((p) => p.id === id) || null);
        navigate(location.pathname, { replace: true, state: null }); // don't reopen on refresh
      }
    }).catch((e) => setError(e.message));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const update = useCallback((p) => setPolls((list) => list?.map((x) => (x.id === p.id ? p : x))), []);
  const drop = useCallback((id) => setPolls((list) => list?.filter((x) => x.id !== id)), []);

  return (
    <div>
      <div className="mb-6 flex items-center justify-between gap-3">
        <h1 className="text-3xl font-bold">My polls</h1>
        <Link to="/create" className="inline-flex items-center gap-1.5 rounded-xl bg-signal px-4 py-2.5 text-sm font-semibold text-white hover:bg-signal/90"><Plus size={16} /> Create poll</Link>
      </div>
      {error && <p className="rounded-lg bg-live/10 px-3 py-2 text-live" role="alert">{error}</p>}
      {!polls && !error && <p className="text-muted">Loading your polls…</p>}
      {polls?.length === 0 && (
        <div className="rounded-2xl border border-dashed border-line p-10 text-center">
          <p className="text-lg font-semibold">No polls yet</p>
          <p className="mt-1 text-muted">Create your first poll and share the link to collect votes.</p>
        </div>
      )}
      <ul className="space-y-4">
        {polls?.map((p) => <PollCard key={p.id} poll={p} onShare={setSharing} onChange={update} onDeleted={drop} />)}
      </ul>
      {sharing && <ShareModal pollId={sharing.id} question={sharing.question} onClose={() => setSharing(null)} />}
    </div>
  );
}
