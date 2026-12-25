import Reveal from './Reveal';

const STEPS = [
  { name: 'Exchanges', detail: 'Binance and Coinbase send their full order books, then every change.' },
  { name: 'Adapters', detail: 'Go services check every message number and reload the book if one is lost.' },
  { name: 'Order book', detail: 'Skip lists keep thousands of prices sorted. USD is converted to USDT.' },
  { name: 'Batching', detail: 'The latest book per market is sent every 50 ms.' },
  { name: 'Your screen', detail: 'A Next.js terminal draws the book as it arrives.' },
];

export default function Pipeline() {
  return (
    <section id="how-it-works" className="border-y border-gray-800 bg-[#0B0E14] scroll-mt-16">
      <div className="max-w-6xl mx-auto px-5 py-20 md:py-28">
        <h2 className="font-display text-3xl md:text-5xl font-semibold tracking-tight text-white max-w-2xl text-balance">
          From the exchange to your screen
        </h2>
        <Reveal>
          <ol className="relative mt-14 grid gap-10 md:grid-cols-5 md:gap-6">
            <span className="landing-line" aria-hidden="true" />
            {STEPS.map((step) => (
              <li key={step.name} className="relative pl-10 md:pl-0 md:pt-10">
                <span
                  className="absolute left-0 top-1 md:top-0 h-3.5 w-3.5 rounded-full border-2 border-amber-400 bg-[#0B0E14]"
                  aria-hidden="true"
                />
                <h3 className="font-semibold text-white">{step.name}</h3>
                <p className="mt-2 text-sm leading-relaxed text-gray-400">{step.detail}</p>
              </li>
            ))}
          </ol>
        </Reveal>
        <p className="mt-14 max-w-2xl text-gray-400 leading-relaxed">
          If an exchange disconnects or goes silent, its prices are removed. The book never compares a
          live quote with one from a connection it knows is gone.
        </p>
      </div>
    </section>
  );
}
