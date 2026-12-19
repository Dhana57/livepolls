import { useState } from "react";
import { QRCodeSVG } from "qrcode.react";
import { Check, Copy, X } from "lucide-react";

export default function ShareModal({ pollId, question, onClose }) {
  const [copied, setCopied] = useState(false);
  const url = `${window.location.origin}/poll/${pollId}`;

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      window.prompt("Copy this link", url);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-ink/50 p-4" onClick={onClose} role="dialog" aria-modal="true" aria-label="Share poll">
      <div className="w-full max-w-sm rounded-2xl bg-card p-6 shadow-xl" onClick={(e) => e.stopPropagation()}>
        <div className="flex items-start justify-between gap-4">
          <div>
            <h2 className="text-xl font-bold">Share this poll</h2>
            <p className="mt-1 text-sm text-muted line-clamp-2">{question}</p>
          </div>
          <button onClick={onClose} aria-label="Close" className="rounded-lg p-1 text-muted hover:bg-paper">
            <X size={20} />
          </button>
        </div>
        <div className="mt-5 flex justify-center rounded-xl border border-line p-4">
          <QRCodeSVG value={url} size={176} fgColor="#0f1830" />
        </div>
        <div className="mt-4 flex items-center gap-2">
          <input readOnly value={url} onFocus={(e) => e.target.select()} className="min-w-0 flex-1 rounded-lg border border-line bg-paper px-3 py-2 text-sm" />
          <button onClick={copy} className="inline-flex items-center gap-1.5 rounded-lg bg-signal px-3 py-2 text-sm font-medium text-white hover:bg-signal/90">
            {copied ? <Check size={16} /> : <Copy size={16} />}
            {copied ? "Copied" : "Copy link"}
          </button>
        </div>
      </div>
    </div>
  );
}
