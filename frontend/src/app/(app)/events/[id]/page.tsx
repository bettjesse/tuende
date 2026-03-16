"use client";

import { useParams, useRouter } from "next/navigation";
import { useEvent } from "@/hooks/useEvents";
import { useCreateHangoutFromEvent } from "@/hooks/useHangouts";
import { useAuth } from "@/lib/auth";
import {
  formatPrice,
  formatDate,
  formatTime,
  getCategoryLabel,
} from "@/lib/utils";

export default function EventDetailPage() {
  const params = useParams();
  const router = useRouter();
  const { user } = useAuth();
  const { data: event, isLoading } = useEvent(params.id as string);
  const createHangout = useCreateHangoutFromEvent();

  const handleLetsGo = async () => {
    if (!user) {
      router.push("/login");
      return;
    }
    if (!event) return;

    try {
      const hangout = await createHangout.mutateAsync(event.id);
      router.push(`/hangouts/${hangout.id}`);
    } catch (err) {
      alert(err instanceof Error ? err.message : "Failed to create hangout");
    }
  };

  if (isLoading) {
    return (
      <div className="text-center py-20 text-gray-400">Loading event...</div>
    );
  }

  if (!event) {
    return (
      <div className="text-center py-20 text-gray-400">Event not found</div>
    );
  }

  return (
    <div className="max-w-2xl mx-auto">
      {/* Hero Image */}
      <div className="h-56 bg-linear-to-br from-orange-100 to-amber-50 rounded-2xl flex items-center justify-center text-6xl mb-6">
        {getCategoryLabel(event.category).split(" ")[0]}
      </div>

      {/* Event Info */}
      <div className="space-y-4">
        <div className="flex items-start justify-between">
          <div>
            <span className="text-sm bg-orange-50 text-orange-700 px-3 py-1 rounded-full font-medium">
              {getCategoryLabel(event.category)}
            </span>
            <h1 className="text-2xl font-bold text-gray-900 mt-3">
              {event.title}
            </h1>
          </div>
          <div className="text-right">
            <div className="text-2xl font-bold text-orange-600">
              {formatPrice(event.price)}
            </div>
            <div className="text-xs text-gray-400">per person</div>
          </div>
        </div>

        <p className="text-gray-600 leading-relaxed">{event.description}</p>

        {/* Details */}
        <div className="bg-gray-50 rounded-xl p-4 space-y-3">
          <div className="flex items-center gap-3">
            <span className="text-lg">📍</span>
            <div>
              <div className="font-medium text-gray-900">
                {event.venue_name}
              </div>
              <div className="text-sm text-gray-500">
                {event.venue_address}
              </div>
            </div>
          </div>
          <div className="flex items-center gap-3">
            <span className="text-lg">📅</span>
            <div className="font-medium text-gray-900">
              {formatDate(event.event_date)}
              {event.event_time && ` at ${formatTime(event.event_time)}`}
            </div>
          </div>
          {event.spots_remaining !== undefined && (
            <div className="flex items-center gap-3">
              <span className="text-lg">👥</span>
              <div className="font-medium text-gray-900">
                {event.spots_remaining} spots remaining
              </div>
            </div>
          )}
        </div>

        {/* CTA */}
        <button
          onClick={handleLetsGo}
          disabled={createHangout.isPending}
          className="w-full bg-orange-600 text-white font-bold text-lg py-4 rounded-xl hover:bg-orange-700 transition disabled:opacity-50 mt-4"
        >
          {createHangout.isPending ? "Creating plan..." : "Tuende! 🚀 Create a Group Plan"}
        </button>
        <p className="text-center text-sm text-gray-400">
          Create a hangout and share the link with your crew
        </p>
      </div>
    </div>
  );
}
