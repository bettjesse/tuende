"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useCreateHangout } from "@/hooks/useHangouts";
import { useAuth } from "@/lib/auth";

export default function CreateHangoutPage() {
  const { user, isLoading: authLoading } = useAuth();
  const router = useRouter();
  const createHangout = useCreateHangout();

  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [location, setLocation] = useState("");
  const [price, setPrice] = useState("");
  const [date, setDate] = useState("");
  const [time, setTime] = useState("");
  const [maxPeople, setMaxPeople] = useState("");
  const [error, setError] = useState("");

  // Redirect to login if not authenticated
  if (!authLoading && !user) {
    localStorage.setItem("tuende_redirect", "/hangouts/create");
    router.push("/login");
    return null;
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");

    try {
      const hangout = await createHangout.mutateAsync({
        title,
        description: description || undefined,
        location: location || undefined,
        price_per_person: parseFloat(price) || 0,
        hangout_date: date,
        hangout_time: time || undefined,
        max_people: maxPeople ? parseInt(maxPeople) : undefined,
      });
      router.push(`/hangouts/${hangout.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create plan");
    }
  };

  if (authLoading) {
    return <div className="text-center py-20 text-gray-400">Loading...</div>;
  }

  return (
    <div className="max-w-lg mx-auto">
      <h1 className="text-2xl font-bold text-gray-900 mb-2">
        Create a Plan 🎯
      </h1>
      <p className="text-gray-500 mb-6">
        Brunch, road trip, game night — whatever you&apos;re planning.
      </p>

      <form onSubmit={handleSubmit} className="space-y-4">
        {/* Title */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            What&apos;s the plan? *
          </label>
          <input
            type="text"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="Girls brunch, Hiking Ngong Hills, Game night..."
            required
            className="w-full px-4 py-3 rounded-xl border border-gray-200 focus:outline-none focus:ring-2 focus:ring-orange-500 focus:border-transparent"
          />
        </div>

        {/* Description */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Details (optional)
          </label>
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="What to bring, what to expect..."
            rows={3}
            className="w-full px-4 py-3 rounded-xl border border-gray-200 focus:outline-none focus:ring-2 focus:ring-orange-500 focus:border-transparent resize-none"
          />
        </div>

        {/* Location */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            📍 Where?
          </label>
          <input
            type="text"
            value={location}
            onChange={(e) => setLocation(e.target.value)}
            placeholder="Art Caffe Westgate, Karura Forest..."
            className="w-full px-4 py-3 rounded-xl border border-gray-200 focus:outline-none focus:ring-2 focus:ring-orange-500 focus:border-transparent"
          />
        </div>

        {/* Date & Time */}
        <div className="grid grid-cols-2 gap-3">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              📅 When? *
            </label>
            <input
              type="date"
              value={date}
              onChange={(e) => setDate(e.target.value)}
              required
              className="w-full px-4 py-3 rounded-xl border border-gray-200 focus:outline-none focus:ring-2 focus:ring-orange-500 focus:border-transparent"
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              🕐 Time
            </label>
            <input
              type="time"
              value={time}
              onChange={(e) => setTime(e.target.value)}
              className="w-full px-4 py-3 rounded-xl border border-gray-200 focus:outline-none focus:ring-2 focus:ring-orange-500 focus:border-transparent"
            />
          </div>
        </div>

        {/* Price & Max People */}
        <div className="grid grid-cols-2 gap-3">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              💰 Cost per person (KES)
            </label>
            <input
              type="number"
              value={price}
              onChange={(e) => setPrice(e.target.value)}
              placeholder="0 for free"
              min="0"
              className="w-full px-4 py-3 rounded-xl border border-gray-200 focus:outline-none focus:ring-2 focus:ring-orange-500 focus:border-transparent"
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              👥 Max people
            </label>
            <input
              type="number"
              value={maxPeople}
              onChange={(e) => setMaxPeople(e.target.value)}
              placeholder="No limit"
              min="2"
              className="w-full px-4 py-3 rounded-xl border border-gray-200 focus:outline-none focus:ring-2 focus:ring-orange-500 focus:border-transparent"
            />
          </div>
        </div>

        {error && (
          <p className="text-red-500 text-sm bg-red-50 p-3 rounded-xl">
            {error}
          </p>
        )}

        <button
          type="submit"
          disabled={createHangout.isPending}
          className="w-full bg-orange-600 text-white font-bold text-lg py-4 rounded-xl hover:bg-orange-700 transition disabled:opacity-50"
        >
          {createHangout.isPending ? "Creating..." : "Create & Share 🚀"}
        </button>

        <p className="text-xs text-gray-400 text-center">
          You&apos;ll get a share link to send to your crew on WhatsApp
        </p>
      </form>
    </div>
  );
}
