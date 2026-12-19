import { useEffect, useRef, useState } from "react";

const API = (import.meta.env.VITE_API_URL || "http://localhost:8080").replace(/\/$/, "");

export const tokenStore = {
  get: () => localStorage.getItem("lp_token"),
  set: (t) => localStorage.setItem("lp_token", t),
  clear: () => localStorage.removeItem("lp_token"),
};

// Anonymous browser id so a visitor can vote once without an account.
export function voterId() {
  let id = localStorage.getItem("lp_voter");
  if (!id) {
    id = crypto.randomUUID();
    localStorage.setItem("lp_voter", id);
  }
  return id;
}

async function request(path, { method = "GET", body } = {}) {
  const headers = { "Content-Type": "application/json" };
  const token = tokenStore.get();
  if (token) headers.Authorization = `Bearer ${token}`;
  let res;
  try {
    res = await fetch(`${API}${path}`, { method, headers, body: body ? JSON.stringify(body) : undefined });
  } catch {
    throw new Error("Cannot reach the server. Check that the backend is running.");
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(data.error || `Request failed (${res.status})`);
    err.status = res.status;
    throw err;
  }
  return data;
}

export const api = {
  register: (b) => request("/api/auth/register", { method: "POST", body: b }),
  login: (b) => request("/api/auth/login", { method: "POST", body: b }),
  me: () => request("/api/auth/me"),
  createPoll: (b) => request("/api/polls", { method: "POST", body: b }),
  myPolls: () => request("/api/my/polls"),
  getPoll: (id) => request(`/api/polls/${id}?voterId=${voterId()}`),
  vote: (id, optionId) => request(`/api/polls/${id}/vote`, { method: "POST", body: { optionId, voterId: voterId() } }),
  toggle: (id) => request(`/api/polls/${id}/status`, { method: "PATCH" }),
  remove: (id) => request(`/api/polls/${id}`, { method: "DELETE" }),
};

export const wsUrl = (id) => `${API.replace(/^http/, "ws")}/ws/polls/${id}`;

// Subscribes to live results for a poll. Reconnects with backoff; the server
// sends a fresh snapshot on every connection so nothing is missed.
export function useLivePoll(pollId, onMessage) {
  const handler = useRef(onMessage);
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    handler.current = onMessage;
  });

  useEffect(() => {
    if (!pollId) return;
    let ws;
    let timer;
    let stopped = false;
    let tries = 0;
    const open = () => {
      ws = new WebSocket(wsUrl(pollId));
      ws.onopen = () => {
        tries = 0;
        setConnected(true);
      };
      ws.onmessage = (e) => {
        try {
          handler.current(JSON.parse(e.data));
        } catch {
          /* ignore malformed frames */
        }
      };
      ws.onclose = () => {
        setConnected(false);
        if (!stopped) timer = setTimeout(open, Math.min(1000 * 2 ** tries++, 10000));
      };
    };
    open();
    return () => {
      stopped = true;
      clearTimeout(timer);
      ws?.close();
    };
  }, [pollId]);

  return connected;
}
