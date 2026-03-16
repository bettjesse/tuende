"use client";

import Link from "next/link";
import { useAuth } from "@/lib/auth";
import { useEvents, useFeaturedEvents } from "@/hooks/useEvents";
import { formatPrice, formatDate, getCategoryEmoji } from "@/lib/utils";

const steps = [
  {
    icon: "🔍",
    title: "Discover",
    desc: "Browse curated weekend events in Nairobi",
  },
  {
    icon: "📲",
    title: "Share",
    desc: "Send the link to your WhatsApp group",
  },
  {
    icon: "💚",
    title: "Commit",
    desc: "Friends tap 'I'm In' and pay via M-Pesa",
  },
  {
    icon: "🚀",
    title: "Go",
    desc: "Everyone who paid shows up. No ghosting.",
  },
];

const categories = [
  { emoji: "🍷", name: "Food & Drink", color: "from-rose-500 to-orange-500" },
  { emoji: "🌿", name: "Outdoors", color: "from-emerald-500 to-teal-500" },
  { emoji: "🎶", name: "Nightlife", color: "from-purple-500 to-pink-500" },
  { emoji: "⚽", name: "Sports", color: "from-blue-500 to-cyan-500" },
  { emoji: "🎨", name: "Arts & Culture", color: "from-amber-500 to-yellow-500" },
];

export default function LandingPage() {
  const { user } = useAuth();
  const { data: featuredEvents } = useFeaturedEvents(3);
  const { data: events } = useEvents("");

  return (
    <div className="min-h-screen bg-[#0a0a1a] text-white overflow-hidden">
      {/* ===== NAVBAR ===== */}
      <nav className="relative z-50">
        <div className="max-w-6xl mx-auto px-6 h-16 flex items-center justify-between">
          <Link href="/" className="text-2xl font-extrabold tracking-tight">
            <span className="text-orange-500">T</span>uende
          </Link>
          <div className="hidden md:flex items-center gap-8 text-sm text-gray-400">
            <Link href="/events" className="hover:text-white transition">
              Events
            </Link>
            <a href="#how-it-works" className="hover:text-white transition">
              How It Works
            </a>
            <a href="#newsletter" className="hover:text-white transition">
              Newsletter
            </a>
          </div>
          <div className="flex items-center gap-3">
            {user ? (
              <>
                <Link
                  href="/hangouts"
                  className="text-sm text-gray-400 hover:text-white transition"
                >
                  My Plans
                </Link>
                <Link
                  href="/events"
                  className="bg-orange-500 hover:bg-orange-600 text-white px-5 py-2 rounded-full text-sm font-semibold transition"
                >
                  Browse Events
                </Link>
              </>
            ) : (
              <>
                <Link
                  href="/login"
                  className="text-sm text-gray-400 hover:text-white transition"
                >
                  Sign In
                </Link>
                <Link
                  href="/login"
                  className="bg-orange-500 hover:bg-orange-600 text-white px-5 py-2 rounded-full text-sm font-semibold transition"
                >
                  Get Started
                </Link>
              </>
            )}
          </div>
        </div>
      </nav>

      {/* ===== HERO ===== */}
      <section className="relative pt-12 pb-24 md:pt-20 md:pb-32">
        {/* Background gradient blobs */}
        <div className="absolute inset-0 overflow-hidden">
          <div className="absolute -top-40 -right-40 w-150 h-150 rounded-full bg-orange-500/20 blur-[120px]" />
          <div className="absolute top-20 -left-40 w-100 h-100 rounded-full bg-purple-600/15 blur-[100px]" />
          <div className="absolute bottom-0 right-1/3 w-75 h-75 rounded-full bg-emerald-500/10 blur-[80px]" />
          {/* Subtle pattern overlay */}
          <div className="absolute inset-0 opacity-[0.03]" style={{
            backgroundImage: `url("data:image/svg+xml,%3Csvg width='60' height='60' viewBox='0 0 60 60' xmlns='http://www.w3.org/2000/svg'%3E%3Cg fill='none' fill-rule='evenodd'%3E%3Cg fill='%23ffffff' fill-opacity='1'%3E%3Cpath d='M36 34v-4h-2v4h-4v2h4v4h2v-4h4v-2h-4zm0-30V0h-2v4h-4v2h4v4h2V6h4V4h-4zM6 34v-4H4v4H0v2h4v4h2v-4h4v-2H6zM6 4V0H4v4H0v2h4v4h2V6h4V4H6z'/%3E%3C/g%3E%3C/g%3E%3C/svg%3E")`,
          }} />
        </div>

        <div className="relative max-w-6xl mx-auto px-6">
          <div className="grid md:grid-cols-2 gap-12 items-center">
            {/* Left — Copy */}
            <div className="space-y-8">
              <div>
                <h1 className="text-5xl md:text-6xl lg:text-7xl font-extrabold leading-[1.1] tracking-tight">
                  Tuende Wapi?
                  <br />
                  <span className="bg-linear-to-r from-orange-400 via-orange-500 to-amber-500 bg-clip-text text-transparent">
                    Sorted.
                  </span>
                </h1>
                <p className="text-lg md:text-xl text-gray-400 mt-6 max-w-lg leading-relaxed">
                  Discover events. Rally your crew. Pay via M-Pesa. Go.
                  <br />
                  <span className="text-gray-500">
                    No more WhatsApp chaos. No more ghosting.
                  </span>
                </p>
              </div>

              <div className="flex flex-wrap gap-4">
                <Link
                  href="/events"
                  className="bg-orange-500 hover:bg-orange-600 text-white px-8 py-3.5 rounded-full font-bold text-lg transition shadow-lg shadow-orange-500/25 hover:shadow-orange-500/40"
                >
                  Explore Events
                </Link>
                <Link
                  href="/hangouts/create"
                  className="border border-gray-700 hover:border-gray-500 text-white px-8 py-3.5 rounded-full font-bold text-lg transition hover:bg-white/5"
                >
                  Create a Plan
                </Link>
              </div>

              {/* Social proof */}
              <div className="flex items-center gap-4 pt-2">
                <div className="flex -space-x-3">
                  {["🧑🏾", "👩🏽", "🧑🏿", "👩🏾", "🧑🏽"].map((emoji, i) => (
                    <div
                      key={i}
                      className="w-10 h-10 rounded-full bg-gray-800 border-2 border-[#0a0a1a] flex items-center justify-center text-lg"
                    >
                      {emoji}
                    </div>
                  ))}
                </div>
                <p className="text-sm text-gray-500">
                  <span className="text-white font-semibold">200+</span> weekend
                  plans made in Nairobi
                </p>
              </div>
            </div>

            {/* Right — Phone Mockup */}
            <div className="relative flex justify-center md:justify-end">
              {/* Phone frame */}
              <div className="relative w-70 md:w-75">
                <div className="bg-gray-900 rounded-[2.5rem] p-3 shadow-2xl shadow-black/50 border border-gray-800">
                  {/* Screen */}
                  <div className="bg-[#111827] rounded-4xl overflow-hidden">
                    {/* Status bar */}
                    <div className="flex items-center justify-between px-6 py-2 text-[10px] text-gray-500">
                      <span>9:41</span>
                      <div className="flex gap-1">
                        <span>📶</span>
                        <span>🔋</span>
                      </div>
                    </div>

                    {/* App header */}
                    <div className="px-4 pb-3">
                      <div className="text-lg font-bold">
                        <span className="text-orange-500">T</span>uende
                      </div>
                      <p className="text-[10px] text-gray-500">
                        This Weekend in Nairobi
                      </p>
                    </div>

                    {/* Event cards in phone */}
                    <div className="px-3 pb-4 space-y-2.5">
                      {(featuredEvents || []).slice(0, 3).map((event, i) => (
                        <div
                          key={event.id}
                          className={`rounded-xl p-3 ${
                            i === 0
                              ? "bg-linear-to-r from-orange-600/30 to-amber-600/20 border border-orange-500/30"
                              : "bg-gray-800/60 border border-gray-700/50"
                          }`}
                        >
                          <div className="flex items-start justify-between">
                            <div className="flex-1 min-w-0">
                              <div className="flex items-center gap-1.5">
                                <span className="text-sm">
                                  {getCategoryEmoji(event.category)}
                                </span>
                                <span className="text-[11px] font-semibold text-white truncate">
                                  {event.title}
                                </span>
                              </div>
                              <p className="text-[9px] text-gray-500 mt-0.5">
                                📍 {event.venue_name}
                              </p>
                              <p className="text-[9px] text-gray-500">
                                {formatDate(event.event_date)}
                              </p>
                            </div>
                            <span className="text-[10px] font-bold text-orange-400 ml-2 whitespace-nowrap">
                              {formatPrice(event.price)}
                            </span>
                          </div>
                          {i === 0 && (
                            <div className="mt-2 bg-orange-500 text-white text-[10px] font-bold py-1.5 rounded-lg text-center">
                              I&apos;m In! 🚀
                            </div>
                          )}
                        </div>
                      ))}

                      {/* Fallback if no events loaded yet */}
                      {(!featuredEvents || featuredEvents.length === 0) && (
                        <>
                          <div className="rounded-xl p-3 bg-linear-to-r from-orange-600/30 to-amber-600/20 border border-orange-500/30">
                            <div className="flex items-center gap-1.5">
                              <span className="text-sm">🍷</span>
                              <span className="text-[11px] font-semibold text-white">Wine Tasting at Cultiva</span>
                            </div>
                            <p className="text-[9px] text-gray-500 mt-0.5">📍 Cultiva, Westlands</p>
                            <div className="mt-2 bg-orange-500 text-white text-[10px] font-bold py-1.5 rounded-lg text-center">
                              I&apos;m In! 🚀
                            </div>
                          </div>
                          <div className="rounded-xl p-3 bg-gray-800/60 border border-gray-700/50">
                            <div className="flex items-center gap-1.5">
                              <span className="text-sm">🌿</span>
                              <span className="text-[11px] font-semibold text-white">Karura Forest Hike</span>
                            </div>
                            <p className="text-[9px] text-gray-500 mt-0.5">📍 Karura Forest</p>
                          </div>
                          <div className="rounded-xl p-3 bg-gray-800/60 border border-gray-700/50">
                            <div className="flex items-center gap-1.5">
                              <span className="text-sm">🎶</span>
                              <span className="text-[11px] font-semibold text-white">Rooftop Sundowner</span>
                            </div>
                            <p className="text-[9px] text-gray-500 mt-0.5">📍 Sky Lounge, Kilimani</p>
                          </div>
                        </>
                      )}
                    </div>

                    {/* M-Pesa confirmation toast */}
                    <div className="mx-3 mb-3 bg-emerald-900/40 border border-emerald-600/30 rounded-lg p-2.5 flex items-center gap-2">
                      <div className="w-6 h-6 rounded-full bg-emerald-500 flex items-center justify-center text-white text-xs">
                        ✓
                      </div>
                      <div>
                        <p className="text-[10px] font-semibold text-emerald-400">
                          M-Pesa Confirmed
                        </p>
                        <p className="text-[8px] text-emerald-600">
                          KES 2,500 · Receipt: SIM20260221
                        </p>
                      </div>
                    </div>

                    {/* Bottom nav */}
                    <div className="flex items-center justify-around py-2.5 border-t border-gray-800 text-gray-600 text-[10px]">
                      <div className="text-center">
                        <span className="text-orange-500">🔥</span>
                        <p className="text-orange-500 font-medium">Events</p>
                      </div>
                      <div className="text-center">
                        <span>📋</span>
                        <p>Plans</p>
                      </div>
                      <div className="text-center">
                        <span>👤</span>
                        <p>Profile</p>
                      </div>
                    </div>
                  </div>
                </div>

                {/* Floating elements around phone */}
                {/* WhatsApp bubble */}
                <div className="absolute -right-8 top-16 bg-[#25D366] text-white rounded-2xl rounded-br-sm px-3 py-2 text-[11px] font-medium shadow-lg shadow-emerald-500/20 animate-bounce-slow">
                  <span className="mr-1">📱</span> Shared to Weekend Squad
                </div>

                {/* Friend avatars floating */}
                <div className="absolute -right-12 top-40 flex flex-col gap-2">
                  {["👩🏽", "🧑🏾", "👩🏾"].map((emoji, i) => (
                    <div
                      key={i}
                      className="w-9 h-9 rounded-full bg-gray-800 border-2 border-emerald-500 flex items-center justify-center text-sm shadow-lg"
                      style={{
                        animationDelay: `${i * 0.3}s`,
                        transform: `translateX(${i * 8}px)`,
                      }}
                    >
                      <span>{emoji}</span>
                      <span className="absolute -bottom-0.5 -right-0.5 w-3.5 h-3.5 bg-emerald-500 rounded-full flex items-center justify-center text-[7px] text-white">
                        ✓
                      </span>
                    </div>
                  ))}
                </div>

                {/* "3 friends joined" pill */}
                <div className="absolute -left-6 bottom-32 bg-gray-800 border border-gray-700 rounded-full px-3 py-1.5 text-[11px] text-gray-300 shadow-lg">
                  <span className="text-emerald-400 font-semibold">3 friends</span> joined
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ===== THE PROBLEM / SOLUTION ===== */}
      <section className="py-20 border-t border-gray-800/50">
        <div className="max-w-6xl mx-auto px-6">
          <div className="grid md:grid-cols-2 gap-16 items-center">
            {/* The old way */}
            <div className="bg-gray-900/50 border border-gray-800 rounded-2xl p-6">
              <h3 className="text-sm font-bold text-red-400 uppercase tracking-wider mb-4">
                Every Thursday in Nairobi
              </h3>
              <div className="space-y-3 text-sm">
                {[
                  { name: "Mike", msg: "Weekend plans?", time: "5:23 PM" },
                  { name: "Liz", msg: "There's a wine tasting at 2K", time: "5:24 PM" },
                  { name: "Brian", msg: "Nah, hiking!", time: "5:26 PM" },
                  { name: "Sarah", msg: "Wine sounds good", time: "5:27 PM" },
                  { name: "Mike", msg: "Who's driving tho?", time: "5:30 PM" },
                ].map((m, i) => (
                  <div key={i} className="flex items-start gap-3">
                    <div className="w-7 h-7 rounded-full bg-gray-800 flex items-center justify-center text-[10px] text-gray-400 shrink-0 mt-0.5">
                      {m.name[0]}
                    </div>
                    <div className="bg-gray-800 rounded-xl rounded-tl-sm px-3 py-2 flex-1">
                      <span className="text-[10px] text-gray-500 font-medium">
                        {m.name}
                      </span>
                      <p className="text-gray-300">{m.msg}</p>
                    </div>
                    <span className="text-[9px] text-gray-700 mt-2">
                      {m.time}
                    </span>
                  </div>
                ))}
                <div className="text-center text-gray-600 text-xs py-2 italic">
                  10 people typing...
                </div>
                <div className="text-center text-gray-700 text-xs py-1">
                  Saturday: Everyone stays home 😴
                </div>
              </div>
            </div>

            {/* The new way */}
            <div className="space-y-6">
              <h2 className="text-3xl md:text-4xl font-extrabold">
                No more{" "}
                <span className="line-through text-gray-600 decoration-red-500">
                  &quot;I&apos;ll confirm later&quot;
                </span>
              </h2>
              <p className="text-lg text-gray-400 leading-relaxed">
                Tuende replaces the endless WhatsApp debate with one link.
                Share it, friends pay via M-Pesa, everyone shows up.
              </p>
              <div className="flex items-center gap-6">
                <div className="text-center">
                  <div className="text-3xl font-extrabold text-orange-500">
                    4
                  </div>
                  <div className="text-xs text-gray-500 mt-0.5">steps</div>
                </div>
                <div className="text-2xl text-gray-700">→</div>
                <div className="flex gap-3">
                  {["🔍", "📲", "💚", "🚀"].map((e, i) => (
                    <div
                      key={i}
                      className="w-11 h-11 rounded-full bg-gray-800 border border-gray-700 flex items-center justify-center text-lg"
                    >
                      {e}
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ===== HOW IT WORKS ===== */}
      <section id="how-it-works" className="py-20 border-t border-gray-800/50">
        <div className="max-w-6xl mx-auto px-6">
          <div className="text-center mb-16">
            <h2 className="text-3xl md:text-4xl font-extrabold">
              How{" "}
              <span className="bg-linear-to-r from-orange-400 to-amber-500 bg-clip-text text-transparent">
                Tuende
              </span>{" "}
              Works
            </h2>
            <p className="text-gray-500 mt-3 text-lg">
              From &quot;tuende wapi?&quot; to &quot;let&apos;s go!&quot; in 60 seconds
            </p>
          </div>

          <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-6">
            {steps.map((step, i) => (
              <div key={i} className="relative group">
                <div className="bg-gray-900/50 border border-gray-800 rounded-2xl p-6 hover:border-orange-500/40 transition-all duration-300 h-full">
                  {/* Step number */}
                  <div className="absolute -top-3 -left-1 bg-orange-500 text-white w-7 h-7 rounded-full flex items-center justify-center text-xs font-bold">
                    {i + 1}
                  </div>
                  <div className="text-4xl mb-4">{step.icon}</div>
                  <h3 className="text-lg font-bold text-white mb-2">
                    {step.title}
                  </h3>
                  <p className="text-sm text-gray-500 leading-relaxed">
                    {step.desc}
                  </p>
                </div>
                {/* Arrow connector */}
                {i < 3 && (
                  <div className="hidden lg:block absolute top-1/2 -right-3 text-gray-700 text-xl">
                    →
                  </div>
                )}
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ===== EVENT PREVIEW ===== */}
      <section className="py-20 border-t border-gray-800/50">
        <div className="max-w-6xl mx-auto px-6">
          <div className="flex items-end justify-between mb-10">
            <div>
              <h2 className="text-3xl md:text-4xl font-extrabold">
                This Weekend in Nairobi
              </h2>
              <p className="text-gray-500 mt-2">
                Real events, real plans. Pick one and rally your crew.
              </p>
            </div>
            <Link
              href="/events"
              className="hidden md:inline-flex text-orange-400 hover:text-orange-300 font-semibold text-sm transition"
            >
              View all events →
            </Link>
          </div>

          {/* Categories */}
          <div className="flex gap-3 mb-8 overflow-x-auto pb-2 scrollbar-hide">
            {categories.map((cat) => (
              <div
                key={cat.name}
                className={`flex items-center gap-2 bg-linear-to-r ${cat.color} bg-opacity-10 rounded-full px-4 py-2 text-sm font-medium whitespace-nowrap`}
                style={{ background: `linear-gradient(135deg, rgba(255,255,255,0.05), rgba(255,255,255,0.02))`, border: '1px solid rgba(255,255,255,0.08)' }}
              >
                <span>{cat.emoji}</span>
                <span className="text-gray-300">{cat.name}</span>
              </div>
            ))}
          </div>

          {/* Event grid */}
          <div className="grid sm:grid-cols-2 lg:grid-cols-3 gap-5">
            {(events || []).slice(0, 6).map((event) => (
              <Link key={event.id} href={`/events/${event.id}`}>
                <div className="bg-gray-900/60 border border-gray-800 rounded-2xl overflow-hidden hover:border-orange-500/40 transition-all duration-300 group cursor-pointer">
                  {/* Image area */}
                  <div className="h-36 bg-linear-to-br from-gray-800 to-gray-900 flex items-center justify-center text-5xl relative">
                    {getCategoryEmoji(event.category)}
                    {event.is_featured && (
                      <span className="absolute top-3 left-3 bg-orange-500 text-[10px] font-bold text-white px-2 py-0.5 rounded-full">
                        FEATURED
                      </span>
                    )}
                  </div>

                  <div className="p-4">
                    <div className="flex items-center justify-between text-[11px] text-gray-500 mb-2">
                      <span className="bg-orange-500/10 text-orange-400 px-2.5 py-0.5 rounded-full font-medium">
                        {event.category.replace("_", " ")}
                      </span>
                      <span>{formatDate(event.event_date)}</span>
                    </div>
                    <h3 className="font-bold text-white group-hover:text-orange-400 transition line-clamp-1">
                      {event.title}
                    </h3>
                    <p className="text-sm text-gray-500 mt-1 line-clamp-1">
                      📍 {event.venue_name}
                    </p>
                    <div className="flex items-center justify-between mt-3 pt-3 border-t border-gray-800">
                      <span className="font-bold text-orange-400">
                        {formatPrice(event.price)}
                      </span>
                      {event.spots_remaining !== undefined &&
                        event.spots_remaining > 0 && (
                          <span className="text-[11px] text-gray-600">
                            {event.spots_remaining} spots
                          </span>
                        )}
                    </div>
                  </div>
                </div>
              </Link>
            ))}
          </div>

          {/* Fallback if no events */}
          {(!events || events.length === 0) && (
            <div className="text-center py-12 text-gray-600">
              Loading this weekend&apos;s events...
            </div>
          )}

          <div className="text-center mt-8 md:hidden">
            <Link
              href="/events"
              className="text-orange-400 hover:text-orange-300 font-semibold text-sm transition"
            >
              View all events →
            </Link>
          </div>
        </div>
      </section>

      {/* ===== WHY TUENDE ===== */}
      <section className="py-20 border-t border-gray-800/50">
        <div className="max-w-6xl mx-auto px-6">
          <h2 className="text-3xl md:text-4xl font-extrabold text-center mb-12">
            Why Tuende?
          </h2>

          <div className="grid sm:grid-cols-2 lg:grid-cols-3 gap-6">
            {[
              {
                icon: "💰",
                title: "M-Pesa Native",
                desc: "Pay with the money that's already in your pocket. STK push — no card needed.",
              },
              {
                icon: "📱",
                title: "WhatsApp Sharing",
                desc: "Share one link to your group. Rich preview with event details. That's it.",
              },
              {
                icon: "🤝",
                title: "No More Ghosting",
                desc: "Money down = commitment. When people pay, they show up.",
              },
              {
                icon: "🎯",
                title: "Curated for Nairobi",
                desc: "Not another generic events app. Made for the Nairobi weekend lifestyle.",
              },
              {
                icon: "⚡",
                title: "60 Seconds",
                desc: "From 'tuende wapi?' to a fully organized plan with paid commitments.",
              },
              {
                icon: "🔗",
                title: "Custom Hangouts",
                desc: "No event? Create your own plan — brunch, game night, road trip. Share the link.",
              },
            ].map((feature, i) => (
              <div
                key={i}
                className="bg-gray-900/30 border border-gray-800/50 rounded-2xl p-6 hover:bg-gray-900/60 transition"
              >
                <div className="text-3xl mb-3">{feature.icon}</div>
                <h3 className="font-bold text-white text-lg mb-2">
                  {feature.title}
                </h3>
                <p className="text-sm text-gray-500 leading-relaxed">
                  {feature.desc}
                </p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ===== NEWSLETTER ===== */}
      <section
        id="newsletter"
        className="py-20 border-t border-gray-800/50"
      >
        <div className="max-w-6xl mx-auto px-6">
          <div className="bg-linear-to-br from-orange-600/20 via-amber-600/10 to-transparent border border-orange-500/20 rounded-3xl p-8 md:p-12 text-center">
            <h2 className="text-3xl md:text-4xl font-extrabold">
              Tuende This Weekend
            </h2>
            <p className="text-gray-400 mt-3 text-lg max-w-lg mx-auto">
              A weekly email with the best things to do in Nairobi this
              weekend. Curated. No spam.
            </p>

            <div className="flex flex-col sm:flex-row gap-3 max-w-md mx-auto mt-8">
              <input
                type="email"
                placeholder="your@email.com"
                className="flex-1 bg-gray-900/80 border border-gray-700 rounded-full px-5 py-3 text-sm text-white placeholder-gray-600 focus:outline-none focus:border-orange-500 transition"
              />
              <button className="bg-orange-500 hover:bg-orange-600 text-white px-6 py-3 rounded-full font-bold text-sm transition shadow-lg shadow-orange-500/20">
                Subscribe
              </button>
            </div>
            <p className="text-[11px] text-gray-600 mt-4">
              Join 500+ Nairobians who never miss a weekend
            </p>

            {/* Preview of newsletter content */}
            <div className="grid sm:grid-cols-3 gap-4 mt-10 text-left">
              {[
                {
                  icon: "🔥",
                  title: "Featured Events",
                  desc: "Top picks for this weekend, handpicked by the Tuende team",
                },
                {
                  icon: "📍",
                  title: "Hidden Gems",
                  desc: "New spots and underrated experiences around Nairobi",
                },
                {
                  icon: "🎉",
                  title: "Tuende Events",
                  desc: "Exclusive experiences hosted by Tuende — supper clubs, sundowners & more",
                },
              ].map((item, i) => (
                <div
                  key={i}
                  className="bg-gray-900/40 border border-gray-800/50 rounded-xl p-4"
                >
                  <div className="text-2xl mb-2">{item.icon}</div>
                  <h4 className="font-semibold text-white text-sm">
                    {item.title}
                  </h4>
                  <p className="text-[11px] text-gray-500 mt-1">{item.desc}</p>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* ===== FOOTER ===== */}
      <footer className="py-12 border-t border-gray-800/50">
        <div className="max-w-6xl mx-auto px-6">
          <div className="flex flex-col md:flex-row items-center justify-between gap-6">
            <div>
              <Link
                href="/"
                className="text-2xl font-extrabold tracking-tight"
              >
                <span className="text-orange-500">T</span>uende
              </Link>
              <p className="text-sm text-gray-600 mt-1">
                Weekend Plans, Sorted.
              </p>
            </div>

            <div className="flex items-center gap-8 text-sm text-gray-500">
              <Link href="/events" className="hover:text-white transition">
                Events
              </Link>
              <Link href="/hangouts/create" className="hover:text-white transition">
                Create Plan
              </Link>
              <a href="#newsletter" className="hover:text-white transition">
                Newsletter
              </a>
            </div>

            <div className="flex items-center gap-4">
              <a
                href="https://twitter.com"
                target="_blank"
                rel="noopener noreferrer"
                className="w-9 h-9 rounded-full bg-gray-800 border border-gray-700 flex items-center justify-center text-gray-500 hover:text-white hover:border-gray-600 transition"
              >
                𝕏
              </a>
              <a
                href="https://instagram.com"
                target="_blank"
                rel="noopener noreferrer"
                className="w-9 h-9 rounded-full bg-gray-800 border border-gray-700 flex items-center justify-center text-gray-500 hover:text-white hover:border-gray-600 transition"
              >
                📷
              </a>
              <a
                href="https://wa.me"
                target="_blank"
                rel="noopener noreferrer"
                className="w-9 h-9 rounded-full bg-gray-800 border border-gray-700 flex items-center justify-center text-gray-500 hover:text-white hover:border-gray-600 transition"
              >
                💬
              </a>
            </div>
          </div>

          <div className="text-center text-[11px] text-gray-700 mt-8">
            © 2026 Tuende. Made with ❤️ in Nairobi.
          </div>
        </div>
      </footer>
    </div>
  );
}
