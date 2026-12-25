'use client';

import { useEffect, useRef } from 'react';

export default function DemoVideo() {
  const ref = useRef<HTMLVideoElement>(null);

  // Play only while visible, and leave it to the viewer if they prefer less motion.
  useEffect(() => {
    const video = ref.current;
    if (!video || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) video.play().catch(() => {});
        else video.pause();
      },
      { threshold: 0.4 },
    );
    observer.observe(video);
    return () => observer.disconnect();
  }, []);

  return (
    <section id="demo" className="max-w-6xl mx-auto px-5 pt-16 md:pt-24 scroll-mt-16">
      <h2 className="font-display text-3xl md:text-5xl font-semibold tracking-tight text-white">
        See it running
      </h2>
      <p className="mt-4 text-gray-400 max-w-xl leading-relaxed">
        A short recording of the terminal on live market data. There is no sound.
      </p>
      <video
        ref={ref}
        className="mt-8 w-full aspect-video rounded-lg border border-gray-800 bg-[#0B0E14]"
        src="/demo/nexus-feed-demo.mp4"
        poster="/demo/nexus-feed-demo.jpg"
        muted
        loop
        playsInline
        controls
        preload="none"
        aria-label="Recording of the Nexus-Feed terminal showing the live order book, the arbitrage panel and switching between markets"
      />
    </section>
  );
}
