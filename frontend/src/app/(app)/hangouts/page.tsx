"use client";

import { useRouter } from "next/navigation";
import Link from "next/link";
import { useMyHangouts } from "@/hooks/useHangouts";
import { useAuth } from "@/lib/auth";
import { formatPrice, formatDate, formatTime } from "@/lib/utils";

export default function MyHangoutsPage() {
  const { user, isLoading: authLoading } = useAuth();
  const router = useRouter();
  const { data: hangouts, isLoading } = useMyHangouts();

  if (!authLoading && !user) {
    router.push("/login");
    return null;
  }

  if (authLoading || isLoading) {
    return (
      <div className="text-center py-20 text-gray-400">Loading...</div>
    );
  }

  return (
    <div className="max-w-2xl mx-auto">
      <h1 className="text-2xl font-bold text-gray-900 mb-6">My Plans 📋</h1>

      {!hangouts || hangouts.length === 0 ? (
        <div className="text-center py-16 space-y-4">
          <p className="text-gray-400 text-lg">No plans yet</p>
          <div className="flex gap-3 justify-center">
            <Link
              href="/hangouts/create"
              className="inline-block bg-orange-600 text-white font-medium px-6 py-3 rounded-xl hover:bg-orange-700 transition"
            >
              Create a Plan
            </Link>
            <Link
              href="/"
              className="inline-block bg-white text-gray-700 border border-gray-200 font-medium px-6 py-3 rounded-xl hover:bg-gray-50 transition"
            >
              Browse Events
            </Link>
          </div>
        </div>
      ) : (
        <div className="space-y-3">
          {hangouts.map((hangout) => (
            <Link key={hangout.id} href={`/hangouts/${hangout.id}`}>
              <div className="bg-white rounded-xl border border-gray-100 p-4 hover:shadow-md transition-shadow">
                <div className="flex items-center justify-between">
                  <div>
                    <h3 className="font-semibold text-gray-900">
                      {hangout.title}
                    </h3>
                    <p className="text-sm text-gray-500 mt-1">
                      {formatDate(hangout.hangout_date)}
                      {hangout.hangout_time &&
                        ` · ${formatTime(hangout.hangout_time)}`}
                      {hangout.location && ` · ${hangout.location}`}
                    </p>
                  </div>
                  <div className="text-right">
                    <div className="font-bold text-orange-600">
                      {formatPrice(hangout.price_per_person)}
                    </div>
                    <div className="text-xs text-gray-400">
                      {hangout.share_code}
                    </div>
                  </div>
                </div>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
