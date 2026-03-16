# Tuende - Weekend Plans, Sorted

> "Tuende wapi? Sorted. Who's in? Paid. Let's go!"

**Tuende** = Swahili for "Let's go!"

---

## 🎯 The Problem

### Target User
Young professionals in Nairobi (25-35) with disposable income who want to do fun things on weekends

### The Pain
- **"Tuende wapi?"** is asked every Thursday/Friday
- Planning group activities is chaos
- WhatsApp groups get flooded with options, nobody commits
- People say "I'm in!" then ghost
- Collecting money for group activities is awkward
- End up doing nothing or same boring spots

### The Coordination Problem
```
Thursday Evening WhatsApp:
───────────────────────────────
Mike: Weekend plans?
Liz: There's a wine tasting at 2K
Brian: Nah, hiking!
Sarah: Wine sounds good
Mike: Where's the hiking?
Brian: Karura, 500 bob
Liz: Who's driving?
*10 people typing...*
*Nobody commits*
*Saturday: Everyone stays home*
───────────────────────────────
```

### Why This Happens
1. **Too many options** → Decision paralysis
2. **No commitment mechanism** → Easy to ghost
3. **Money collection is awkward** → "Send me later" never happens
4. **No single source of truth** → Plans get lost in chat

### The Money Problem
- Organizer pays upfront, chases people for money
- "I'll M-Pesa you" → Never happens
- Friendships strained over KES 500
- Some people avoid group plans entirely

---

## 💡 The Solution

### Core Insight
> Make commitment EASY (one tap) and REAL (money down).

### What Tuende Does

1. **Discover** → Browse curated weekend events in Nairobi
2. **Share** → Send event link to your WhatsApp group
3. **Commit** → Friends tap "I'm In" and pay via M-Pesa
4. **Go** → Everyone who paid shows up. No ghosting.
5. **Remember** → Share photos, rate the experience

### The Magic
```
OLD WAY:
Discover → Discuss → Debate → Delay → Do Nothing

TUENDE WAY:
Discover → Share → Pay → Go
```

---

## 🏗️ Architecture

- **Backend**: Go + Gin + GORM + PostgreSQL
- **Frontend**: Next.js 14 + Tailwind CSS
- **Payments**: M-Pesa Daraja API
- **Messaging**: WhatsApp Business API

---

## 🚀 Vision: Beyond the MVP

Tuende starts as a weekend plans app. But the real play is becoming **Nairobi's lifestyle platform** — the place where young professionals discover what to do, who to do it with, and make it happen.

### Phase 1: The App (NOW)
- Event discovery + group coordination + M-Pesa payments
- WhatsApp-native sharing (links, reminders)
- Custom hangouts (brunch, game nights, road trips)

### Phase 2: The Newsletter
- **"Tuende This Weekend"** — a weekly curated email/WhatsApp broadcast
- Top 10 things happening in Nairobi this weekend
- Insider picks, hidden gems, new spots
- Becomes the go-to source for "what's happening"
- Builds audience outside the app → drives downloads
- Monetizable via sponsored placements from venues/brands

### Phase 3: Tuende Events (Our Own)
- Host **Tuende-branded experiences**: rooftop sundowners, art walks, supper clubs, hiking series
- Premium curated events with guaranteed vibes
- Builds the brand from "app" to "lifestyle"
- Higher margins — we set the price, we control the experience
- Creates FOMO content for socials → organic growth

### Phase 4: Tuende Media
- Become the **culture + lifestyle media brand** for young Nairobi
- Content verticals:
  - 🎬 Short-form video: "48 Hours in Nairobi" series, event recaps, spot reviews
  - 📸 Photo stories: Weekend highlights, "People of Tuende"
  - 🎙️ Podcast: Interviews with event organizers, chefs, DJs, founders
  - ✍️ Blog/Editorial: "Best brunch spots 2026", "Hidden Nairobi" guides
- User-generated content from hangout photos/reviews feeds the content machine
- Brand partnerships + sponsored content revenue

### Phase 5: Platform & Expansion
- **Venue partnerships**: Exclusive deals, priority bookings for Tuende users
- **Organizer tools**: Let anyone create ticketed events on Tuende (like Eventbrite but social-first)
- **Expand to other cities**: Mombasa, Kigali, Dar es Salaam, Lagos, Accra
- **Corporate**: Team outings, company events, offsites
- **Memberships**: Tuende Premium — early access to events, exclusive experiences, no booking fees

### Revenue Evolution
```
Phase 1: Transaction fees (5-10% on M-Pesa payments)
Phase 2: Newsletter sponsorships + promoted events
Phase 3: Event ticket sales (own events, higher margin)
Phase 4: Brand deals, sponsored content, media partnerships
Phase 5: Platform fees, memberships, corporate packages
```

### The Moat
- **Network effects**: More people → more hangouts → more fun → more people
- **Content flywheel**: Events → Photos/Reviews → Content → Discovery → More events
- **Brand**: "Tuende" becomes a verb — "Let's Tuende this weekend"
- **Data**: We know what young Nairobi does on weekends → powerful for brands

### Comparable Companies (Different Markets)
| Company | What They Do | Our Angle |
|---------|-------------|-----------|
| Eventbrite | Event ticketing | We add the social layer (groups, sharing, coordination) |
| Fever | Curated experiences | We're mobile-money native + WhatsApp native |
| The Infatuation | Food/culture media | We start from action (booking) not just content |
| Dice | Music events + social | We cover ALL lifestyle, not just music |
| Supper Club (concept) | Curated dinners | We make this scalable via tech |

### The One-Liner
> **Tuende is the lifestyle operating system for young Africa — discover, commit, go, remember.**

---

*Status: Building MVP*
*Let's go! 🚀*
