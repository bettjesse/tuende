import Link from "next/link";
import { Event } from "@/lib/types";
import { formatPrice, formatDate, formatTime, getCategoryEmoji } from "@/lib/utils";

interface EventCardProps {
  event: Event;
}

export default function EventCard({ event }: EventCardProps) {
  return (
    <Link href={`/events/${event.id}`}>
      <div className="bg-white rounded-2xl border border-gray-100 overflow-hidden hover:shadow-lg transition-shadow duration-200 group">
        {/* Image placeholder */}
        <div className="h-40 bg-linear-to-br from-orange-100 to-amber-50 flex items-center justify-center text-4xl">
          {getCategoryEmoji(event.category)}
        </div>

        <div className="p-4">
          {/* Category + Date */}
          <div className="flex items-center justify-between text-xs text-gray-500 mb-2">
            <span className="bg-orange-50 text-orange-700 px-2 py-0.5 rounded-full font-medium">
              {event.category.replace("_", " ")}
            </span>
            <span>
              {formatDate(event.event_date)}
              {event.event_time && ` · ${formatTime(event.event_time)}`}
            </span>
          </div>

          {/* Title */}
          <h3 className="font-semibold text-gray-900 group-hover:text-orange-600 transition-colors line-clamp-1">
            {event.title}
          </h3>

          {/* Venue */}
          <p className="text-sm text-gray-500 mt-1 line-clamp-1">
            📍 {event.venue_name}
          </p>

          {/* Price + Spots */}
          <div className="flex items-center justify-between mt-3 pt-3 border-t border-gray-50">
            <span className="font-bold text-orange-600">
              {formatPrice(event.price)}
            </span>
            {event.spots_remaining !== undefined && event.spots_remaining > 0 && (
              <span className="text-xs text-gray-400">
                {event.spots_remaining} spots left
              </span>
            )}
          </div>
        </div>
      </div>
    </Link>
  );
}
