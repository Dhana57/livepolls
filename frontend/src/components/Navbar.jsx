import { Link, NavLink, useNavigate } from "react-router-dom";
import { LogOut, Plus, Radio } from "lucide-react";
import { useAuth } from "../context/AuthContext.jsx";

export default function Navbar() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  return (
    <header className="sticky top-0 z-40 border-b border-line bg-paper/85 backdrop-blur">
      <div className="mx-auto flex h-16 max-w-5xl items-center justify-between gap-3 px-4">
        <Link to="/" className="flex items-center gap-2 text-xl font-extrabold tracking-tight">
          <span className="grid size-8 place-items-center rounded-lg bg-signal text-white"><Radio size={18} /></span>
          Quorum
        </Link>
        <nav className="flex items-center gap-2 text-sm font-medium">
          {user ? (
            <>
              <NavLink to="/dashboard" className="hidden rounded-lg px-3 py-2 hover:bg-white sm:block">My polls</NavLink>
              <Link to="/create" className="inline-flex items-center gap-1.5 rounded-lg bg-signal px-3 py-2 text-white hover:bg-signal/90">
                <Plus size={16} /> Create poll
              </Link>
              <button
                onClick={() => { logout(); navigate("/"); }}
                className="inline-flex items-center gap-1.5 rounded-lg px-3 py-2 text-muted hover:bg-white"
                aria-label="Log out"
              >
                <LogOut size={16} /> <span className="hidden sm:inline">Log out</span>
              </button>
            </>
          ) : (
            <>
              <Link to="/auth" className="rounded-lg px-3 py-2 hover:bg-white">Log in</Link>
              <Link to="/auth?mode=signup" className="rounded-lg bg-ink px-3 py-2 text-white hover:bg-ink/90">Sign up</Link>
            </>
          )}
        </nav>
      </div>
    </header>
  );
}
