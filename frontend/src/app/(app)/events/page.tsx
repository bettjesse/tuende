"use client";

import { useState } from "react";
import { useEvents, useFeaturedEvents } from "@/hooks/useEvents";
import { Category } from "@/lib/types";
import EventCard from "@/components/EventCard";
import CategoryFilter from "@/components/CategoryFilter";

export default function EventsPage() {
  const [category, setCategory] = useState<Category | "">("");
  const { data: events, isLoading } = useEvents(category);
  const { data: featuredEvents } = useFeaturedEvents(4);

  return (
    <div className="space-y-8">
      {/* Header */}
      <section className="text-center py-4">
        <h1 className="text-3xl font-bold text-gray-900">
          Discover Events 🎉
        </h1>
        <p className="text-gray-500 mt-1">
          Weekend plans in Nairobi — pick one, rally your crew.
        </p>
      </section>

      {/* Featured Events */}
      {featuredEvents && featuredEvents.length > 0 && (
        <section>
          <h2 className="text-xl font-bold text-gray-900 mb-4">
            🔥 Featured This Weekend
          </h2>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            {featuredEvents.map((event) => (
              <EventCard key={event.id} event={event} />
            ))}
          </div>
        </section>
      )}

      {/* All Events */}
      <section>
        <h2 className="text-xl font-bold text-gray-900 mb-4">
          📅 Upcoming Events
        </h2>

        <CategoryFilter
          selected={category}
          onSelect={(c) => setCategory(c as Category | "")}
        />

        {isLoading ? (
          <div className="text-center py-12 text-gray-400">
            Loading events...
          </div>
        ) : !events || events.length === 0 ? (
          <div className="text-center py-12 text-gray-400">
            No events found. Check back soon!
          </div>
        ) : (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 mt-4">
            {events.map((event) => (
              <EventCard key={event.id} event={event} />
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
