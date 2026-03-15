import Countdown from "./components/Countdown";
import UpcomingSessions from "./components/UpcomingSessions";
import BuyMeACoffee from "./components/BuyMeACoffee";

export default function Home() {
  return (
    <main className="min-h-screen bg-black text-white">
      {/* Header */}
      <header className="border-b border-zinc-800">
        <div className="max-w-3xl mx-auto px-4 sm:px-6 py-4 flex items-center gap-3">
          <span className="w-3 h-8 bg-[#e10600] rounded-sm" />
          <span className="text-xl font-bold tracking-tight uppercase">
            F1 Calendar
          </span>
        </div>
      </header>

      {/* Content */}
      <div className="max-w-3xl mx-auto px-4 sm:px-6">
        <Countdown />
        <div className="border-t border-zinc-800" />
        <UpcomingSessions />
        <div className="border-t border-zinc-800" />
        <BuyMeACoffee />
      </div>
    </main>
  );
}
