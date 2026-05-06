import { LogOut, Target, Users, ClipboardList } from "lucide-react";
import { Link, NavLink, Outlet } from "react-router-dom";

import { useAuth } from "@/hooks/useAuth";

export function Layout() {
  const { user, logout, accessToken } = useAuth();
  return (
    <div className="min-h-screen flex flex-col">
      <header className="bg-white border-b sticky top-0 z-10">
        <div className="max-w-6xl mx-auto px-4 h-14 flex items-center justify-between">
          <Link to="/" className="flex items-center gap-2 text-brand-600 font-bold">
            <Target /> Perf Review
          </Link>
          {accessToken && (
            <nav className="flex items-center gap-3 text-sm">
              <NavLink to="/" end className={({ isActive }) =>
                `flex items-center gap-1 px-3 py-1.5 rounded ${isActive ? "bg-brand-50 text-brand-600" : "hover:bg-slate-100"}`}>
                <Target size={14} /> My Goals
              </NavLink>
              {(user?.role === "manager" || user?.role === "admin") && (
                <NavLink to="/team" className={({ isActive }) =>
                  `flex items-center gap-1 px-3 py-1.5 rounded ${isActive ? "bg-brand-50 text-brand-600" : "hover:bg-slate-100"}`}>
                  <Users size={14} /> Team
                </NavLink>
              )}
              <NavLink to="/reviews" className={({ isActive }) =>
                `flex items-center gap-1 px-3 py-1.5 rounded ${isActive ? "bg-brand-50 text-brand-600" : "hover:bg-slate-100"}`}>
                <ClipboardList size={14} /> Reviews
              </NavLink>
              <span className="text-slate-500 hidden sm:inline">{user?.full_name}</span>
              <button onClick={logout}
                className="flex items-center gap-1 px-3 py-1.5 rounded hover:bg-slate-100 text-slate-600">
                <LogOut size={14} /> Sign out
              </button>
            </nav>
          )}
        </div>
      </header>
      <main className="flex-1 max-w-6xl mx-auto px-4 py-8 w-full">
        <Outlet />
      </main>
    </div>
  );
}
