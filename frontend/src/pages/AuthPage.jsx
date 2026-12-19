import { useState } from "react";
import { useLocation, useNavigate, useSearchParams } from "react-router-dom";
import { Loader2 } from "lucide-react";
import { useAuth } from "../context/AuthContext.jsx";

export default function AuthPage() {
  const [params] = useSearchParams();
  const [mode, setMode] = useState(params.get("mode") === "signup" ? "signup" : "login");
  const [form, setForm] = useState({ name: "", email: "", password: "" });
  const [errors, setErrors] = useState({});
  const [serverError, setServerError] = useState("");
  const [busy, setBusy] = useState(false);
  const { login, register } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const signup = mode === "signup";

  const set = (k) => (e) => {
    setForm({ ...form, [k]: e.target.value });
    setErrors({ ...errors, [k]: "" });
  };

  const validate = () => {
    const e = {};
    if (signup && form.name.trim().length < 2) e.name = "Enter your name (2+ characters).";
    if (!/^\S+@\S+\.\S+$/.test(form.email)) e.email = "Enter a valid email address.";
    if (form.password.length < 6) e.password = "Password must be at least 6 characters.";
    setErrors(e);
    return Object.keys(e).length === 0;
  };

  const submit = async (ev) => {
    ev.preventDefault();
    setServerError("");
    if (!validate()) return;
    setBusy(true);
    try {
      if (signup) await register(form.name.trim(), form.email.trim(), form.password);
      else await login(form.email.trim(), form.password);
      navigate(location.state?.from || "/dashboard", { replace: true });
    } catch (err) {
      setServerError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const field = (k, label, type = "text", auto) => (
    <div>
      <label htmlFor={k} className="mb-1.5 block text-sm font-semibold">{label}</label>
      <input
        id={k}
        type={type}
        autoComplete={auto}
        value={form[k]}
        onChange={set(k)}
        aria-invalid={Boolean(errors[k])}
        className={`w-full rounded-xl border bg-white px-4 py-3 ${errors[k] ? "border-live" : "border-line"}`}
      />
      {errors[k] && <p className="mt-1 text-sm text-live">{errors[k]}</p>}
    </div>
  );

  return (
    <div className="mx-auto max-w-md rounded-3xl border border-line bg-card p-6 shadow-sm sm:p-8">
      <div className="mb-6 grid grid-cols-2 rounded-xl bg-paper p-1 text-sm font-semibold" role="tablist">
        {["login", "signup"].map((m) => (
          <button
            key={m}
            role="tab"
            aria-selected={mode === m}
            onClick={() => { setMode(m); setErrors({}); setServerError(""); }}
            className={`rounded-lg py-2 ${mode === m ? "bg-white shadow-sm" : "text-muted"}`}
          >
            {m === "login" ? "Log in" : "Sign up"}
          </button>
        ))}
      </div>
      <h1 className="mb-5 text-2xl font-bold">{signup ? "Create your account" : "Welcome back"}</h1>
      <form onSubmit={submit} className="space-y-4" noValidate>
        {signup && field("name", "Name", "text", "name")}
        {field("email", "Email", "email", "email")}
        {field("password", "Password", "password", signup ? "new-password" : "current-password")}
        {serverError && <p className="rounded-lg bg-live/10 px-3 py-2 text-sm text-live" role="alert">{serverError}</p>}
        <button disabled={busy} className="flex w-full items-center justify-center gap-2 rounded-xl bg-signal py-3 font-semibold text-white hover:bg-signal/90 disabled:opacity-60">
          {busy && <Loader2 size={18} className="animate-spin" />}
          {signup ? "Create account" : "Log in"}
        </button>
      </form>
    </div>
  );
}
