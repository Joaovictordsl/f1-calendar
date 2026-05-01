"use client";

import { useEffect, useState } from "react";
import { API_URL } from "@/lib/api";

interface Session {
  id: number;
  country: string;
  circuit: string;
  sessionName: string;
  sessionType: string;
  startTime: string;
  endTime: string;
  round: number;
  year: number;
}

interface CountdownResponse {
  session: Session;
  timeRemaining: number;
  isActive: boolean;
  localTime: string;
  utcTime: string;
}

interface CountdownViewModel {
  country: string;
  sessionName: string;
  sessionType: string;
  days: number;
  hours: number;
  minutes: number;
  seconds: number;
  started: boolean;
}

const SESSION_TYPE_COLORS: Record<string, string> = {
  Race: "bg-[#e10600]",
  Qualifying: "bg-yellow-500",
  Practice: "bg-blue-600",
  "Sprint Qualifying": "bg-purple-600",
  Sprint: "bg-purple-500",
};

function TypeBadge({ type }: { type: string }) {
  const color = SESSION_TYPE_COLORS[type] ?? "bg-zinc-600";
  return (
    <span
      className={`inline-block ${color} text-white text-xs font-bold px-3 py-1 rounded-full uppercase tracking-widest`}
    >
      {type}
    </span>
  );
}

function TimeBox({ value, label }: { value: number; label: string }) {
  return (
    <div className="flex flex-col items-center bg-zinc-900 border border-zinc-800 rounded-xl p-3 sm:p-7 flex-1">
      <span className="text-3xl sm:text-6xl font-bold font-mono tabular-nums leading-none">
        {String(value).padStart(2, "0")}
      </span>
      <span className="text-[10px] sm:text-xs text-zinc-500 mt-2 tracking-widest">
        {label}
      </span>
    </div>
  );
}

export default function Countdown() {
  const [data, setData] = useState<CountdownViewModel | null>(null);
  const [started, setStarted] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const src = new EventSource(`${API_URL}/api/sessions/stream`);

    src.onmessage = (e) => {
      const parsed: CountdownResponse = JSON.parse(e.data);
      const totalSeconds = Math.max(parsed.timeRemaining, 0);
      const days = Math.floor(totalSeconds / 86400);
      const hours = Math.floor((totalSeconds % 86400) / 3600);
      const minutes = Math.floor((totalSeconds % 3600) / 60);
      const seconds = totalSeconds % 60;

      setData({
        country: parsed.session.country,
        sessionName: parsed.session.sessionName,
        sessionType: parsed.session.sessionType,
        days,
        hours,
        minutes,
        seconds,
        started: parsed.isActive,
      });

      if (parsed.isActive) {
        setStarted(true);
        src.close();
      }
    };

    src.onerror = () => {
      setError("Connection to the backend was lost. Is the Go server running?");
      src.close();
    };

    return () => src.close();
  }, []);

  if (error) {
    return (
      <div className="text-center py-12 sm:py-20">
        <p className="text-[#e10600] font-semibold">{error}</p>
        <p className="text-zinc-500 text-sm mt-2">
          Start the backend in{" "}
          <code className="bg-zinc-900 px-2 py-0.5 rounded">backend/cmd/api</code>{" "}
          with <code className="bg-zinc-900 px-2 py-0.5 rounded">go run .</code>
        </p>
      </div>
    );
  }

  if (!data) {
    return (
      <div className="text-center py-12 sm:py-20">
        <div className="w-8 h-8 border-2 border-[#e10600] border-t-transparent rounded-full animate-spin mx-auto mb-4" />
        <p className="text-zinc-500">Connecting to live data…</p>
      </div>
    );
  }

  if (started) {
    return (
      <div className="text-center py-12 sm:py-20">
        <div className="text-5xl sm:text-6xl mb-4 sm:mb-6">🏁</div>
        <h2 className="text-2xl sm:text-3xl font-bold mb-1">{data.country}</h2>
        <p className="text-zinc-400 mb-4">{data.sessionName}</p>
        <p className="text-green-400 text-xl font-semibold">
          Session has started!
        </p>
      </div>
    );
  }

  return (
    <section className="text-center py-8 sm:py-12">
      <TypeBadge type={data.sessionType} />
      <h2 className="text-3xl sm:text-5xl font-bold mt-4 mb-1 tracking-tight">
        {data.country}
      </h2>
      <p className="text-zinc-400 text-base sm:text-lg mb-8 sm:mb-10">
        {data.sessionName}
      </p>

      <div className="flex justify-center gap-2 sm:gap-4">
        <TimeBox value={data.days} label="DAYS" />
        <TimeBox value={data.hours} label="HRS" />
        <TimeBox value={data.minutes} label="MIN" />
        <TimeBox value={data.seconds} label="SEC" />
      </div>
    </section>
  );
}
