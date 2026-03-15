export default function BuyMeACoffee() {
  return (
    <section className="py-10 text-center">
      <p className="text-zinc-400 text-sm mb-4 max-w-sm mx-auto">
        Enjoying F1 Calendar? Your support helps keep the app updated and
        new features coming every season. ☕
      </p>
      <a
        href="https://www.buymeacoffee.com/yourusername"
        target="_blank"
        rel="noopener noreferrer"
        className="inline-flex items-center gap-2 bg-[#FFDD00] hover:bg-yellow-300 transition-colors text-black font-semibold text-sm px-5 py-2.5 rounded-full"
      >
        <span>☕</span>
        Buy me a coffee
      </a>
    </section>
  );
}
