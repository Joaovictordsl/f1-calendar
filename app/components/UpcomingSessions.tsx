"use client";

import { useEffect, useState } from "react";
import { API_URL } from "@/lib/api";

interface Session {
  country: string;
  session_name: string;
  session_type: string;
  start_time: string;
}

const TYPE_COLORS: Record<string, string> = {
  Race: "bg-[#e10600]",
  Qualifying: "bg-yellow-500",
  Practice: "bg-blue-600",
  "Sprint Qualifying": "bg-purple-600",
  Sprint: "bg-purple-500",
};

function TypeBadge({ type }: { type: string }) {
  const color = TYPE_COLORS[type] ?? "bg-zinc-600";
  return (
    <span
      className={`inline-block ${color} text-white text-[11px] font-bold px-2 py-0.5 rounded uppercase tracking-wide whitespace-nowrap`}
    >
      {type}
    </span>
  );
}

function formatDate(iso: string) {
  const d = new Date(iso);
  return {
    date: d.toLocaleDateString("en-US", { month: "short", day: "numeric" }),
    time: d.toLocaleTimeString("en-US", {
      hour: "2-digit",
      minute: "2-digit",
    }),
  };
}

export default function UpcomingSessions() {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetch(`${API_URL}/api/sessions`)
      .then((r) => {
        if (!r.ok) throw new Error("Failed to fetch sessions");
        return r.json();
      })
      .then((data: Session[]) => {
        setSessions(data.slice(0, 12));
        setLoading(false);
      })
      .catch(() => {
        setError("Could not load upcoming sessions.");
        setLoading(false);
      });
  }, []);

  return (
    <section className="mt-10 sm:mt-16 mb-8 sm:mb-12">
      <h3 className="text-xs font-semibold text-zinc-500 uppercase tracking-widest mb-4">
        Upcoming Sessions
      </h3>

      {loading && (
        <div className="text-zinc-600 text-sm animate-pulse py-4">
          Loading…
        </div>
      )}

      {error && <div className="text-[#e10600] text-sm py-4">{error}</div>}

      {!loading && !error && sessions.length === 0 && (
        <div className="text-zinc-600 text-sm py-4">
          No upcoming sessions found.
        </div>
      )}

      <ul className="space-y-2">
        {sessions.map((s, i) => {
          const { date, time } = formatDate(s.start_time);
          return (
            <li
              key={i}
              className="flex items-center justify-between bg-zinc-900 border border-zinc-800 rounded-lg px-3 sm:px-4 py-3 gap-2 sm:gap-4"
            >
              <div className="flex items-center gap-3 min-w-0">
                <TypeBadge type={s.session_type} />
                <div className="min-w-0">
                  <p className="font-semibold truncate">{s.country}</p>
                  <p className="text-xs text-zinc-500 truncate">
                    {s.session_name}
                  </p>
                </div>
              </div>
              <div className="text-right text-sm text-zinc-400 shrink-0">
                <p>{date}</p>
                <p className="text-zinc-600">{time}</p>
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
