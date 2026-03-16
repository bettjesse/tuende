"use client";

import { useParams, useRouter } from "next/navigation";
import { useHangoutByCode } from "@/hooks/useHangouts";
import { useRSVPToHangout } from "@/hooks/useRSVP";
import { useAuth } from "@/lib/auth";
import { formatPrice, formatDate, formatTime } from "@/lib/utils";

export default function JoinPage() {
  const params = useParams();
  const router = useRouter();
  const { user } = useAuth();
  const { data: hangout, isLoading } = useHangoutByCode(params.code as string);

  // We need the hangout ID for the RSVP mutation, so only create it when hangout is loaded
  const rsvpMutation = useRSVPToHangout(hangout?.id || "");

  const handleJoin = async () => {
    if (!user) {
      localStorage.setItem("tuende_redirect", `/join/${params.code}`);
      router.push("/login");
      return;
    }
    if (!hangout) return;

    try {
      await rsvpMutation.mutateAsync();
      router.push(`/hangouts/${hangout.id}`);
    } catch (err) {
      alert(err instanceof Error ? err.message : "Failed to join");
    }
  };

  if (isLoading) {
    return (
      <div className="text-center py-20 text-gray-400">Loading...</div>
    );
  }

  if (!hangout) {
    return (
      <div className="text-center py-20">
        <h1 className="text-xl font-bold text-gray-900">
          Plan not found 😕
        </h1>
        <p className="text-gray-500 mt-2">
          This share link may have expired or been cancelled.
        </p>
      </div>
    );
  }

  return (
    <div className="min-h-[60vh] flex items-center justify-center">
      <div className="max-w-sm w-full text-center space-y-6">
        <div>
          <p className="text-sm text-orange-600 font-medium mb-2">
            You&apos;ve been invited!
          </p>
          <h1 className="text-2xl font-bold text-gray-900">
            {hangout.title}
          </h1>
        </div>

        <div className="bg-white rounded-xl border border-gray-100 p-5 text-left space-y-3">
          <div className="flex items-center gap-3">
            <span>📅</span>
            <span className="text-gray-900">
              {formatDate(hangout.hangout_date)}
              {hangout.hangout_time &&
                ` at ${formatTime(hangout.hangout_time)}`}
            </span>
          </div>
          {hangout.location && (
            <div className="flex items-center gap-3">
              <span>📍</span>
              <span className="text-gray-900">{hangout.location}</span>
            </div>
          )}
          <div className="flex items-center gap-3">
            <span>💰</span>
            <span className="font-bold text-orange-600">
              {formatPrice(hangout.price_per_person)}
            </span>
          </div>
        </div>

        <button
          onClick={handleJoin}
          disabled={rsvpMutation.isPending}
          className="w-full bg-orange-600 text-white font-bold text-lg py-4 rounded-xl hover:bg-orange-700 transition disabled:opacity-50"
        >
          {rsvpMutation.isPending ? "Joining..." : "I'm In! 🙋"}
        </button>
      </div>
    </div>
  );
}
