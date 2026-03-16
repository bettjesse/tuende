"use client";

import { useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { useHangout } from "@/hooks/useHangouts";
import { useHangoutRSVPs, useRSVPToHangout } from "@/hooks/useRSVP";
import { useInitiatePayment } from "@/hooks/usePayment";
import { useAuth } from "@/lib/auth";
import {
  formatPrice,
  formatDate,
  formatTime,
  getWhatsAppShareLink,
  getShareUrl,
} from "@/lib/utils";

export default function HangoutDetailPage() {
  const params = useParams();
  const router = useRouter();
  const hangoutId = params.id as string;
  const { user } = useAuth();
  const { data: hangout, isLoading } = useHangout(hangoutId);
  const { data: rsvps = [] } = useHangoutRSVPs(hangoutId);
  const rsvpMutation = useRSVPToHangout(hangoutId);
  const payMutation = useInitiatePayment(hangoutId);
  const [copied, setCopied] = useState(false);
  const [payPhone, setPayPhone] = useState("");
  const [showPayModal, setShowPayModal] = useState(false);

  const handleRSVP = async () => {
    if (!user) {
      router.push("/login");
      return;
    }
    try {
      await rsvpMutation.mutateAsync();
    } catch (err) {
      alert(err instanceof Error ? err.message : "Failed to RSVP");
    }
  };

  const handleCopyLink = async () => {
    if (!hangout) return;
    const url = getShareUrl(hangout.share_code);
    await navigator.clipboard.writeText(url);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const userHasRSVPd = user && rsvps.some((r) => r.user_id === user.id);
  const userRSVP = user ? rsvps.find((r) => r.user_id === user.id) : null;
  const needsPayment = userRSVP && userRSVP.status === "pending" && hangout && hangout.price_per_person > 0;

  const handlePay = async () => {
    if (!userRSVP || !hangout) return;

    let phone = payPhone.replace(/\s/g, "");
    if (phone.startsWith("0")) {
      phone = "254" + phone.slice(1);
    } else if (phone.startsWith("+254")) {
      phone = phone.slice(1);
    }

    try {
      await payMutation.mutateAsync({ rsvpId: userRSVP.id, phone });
      alert("Check your phone for the M-Pesa prompt! 📱");
      setShowPayModal(false);
    } catch (err) {
      alert(err instanceof Error ? err.message : "Payment failed");
    }
  };

  if (isLoading) {
    return (
      <div className="text-center py-20 text-gray-400">
        Loading hangout...
      </div>
    );
  }

  if (!hangout) {
    return (
      <div className="text-center py-20 text-gray-400">
        Hangout not found
      </div>
    );
  }

  const paidCount = rsvps.filter((r) => r.status === "paid").length;
  const pendingCount = rsvps.filter((r) => r.status === "pending").length;

  return (
    <div className="max-w-2xl mx-auto space-y-6">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-bold text-gray-900">{hangout.title}</h1>
        {hangout.description && (
          <p className="text-gray-600 mt-2">{hangout.description}</p>
        )}
      </div>

      {/* Details Card */}
      <div className="bg-white rounded-xl border border-gray-100 p-5 space-y-3">
        <div className="flex items-center gap-3">
          <span className="text-lg">📅</span>
          <span className="text-gray-900 font-medium">
            {formatDate(hangout.hangout_date)}
            {hangout.hangout_time &&
              ` at ${formatTime(hangout.hangout_time)}`}
          </span>
        </div>
        {hangout.location && (
          <div className="flex items-center gap-3">
            <span className="text-lg">📍</span>
            <span className="text-gray-900">{hangout.location}</span>
          </div>
        )}
        <div className="flex items-center gap-3">
          <span className="text-lg">💰</span>
          <span className="font-bold text-orange-600">
            {formatPrice(hangout.price_per_person)}
          </span>
          <span className="text-gray-400 text-sm">per person</span>
        </div>
        <div className="flex items-center gap-3">
          <span className="text-lg">👥</span>
          <span className="text-gray-900">
            {paidCount} paid · {pendingCount} pending
            {hangout.max_people && ` · ${hangout.max_people} max`}
          </span>
        </div>
      </div>

      {/* Share Section */}
      <div className="bg-orange-50 rounded-xl p-5">
        <h3 className="font-bold text-gray-900 mb-3">
          📲 Share with your crew
        </h3>
        <div className="flex gap-2">
          <button
            onClick={handleCopyLink}
            className="flex-1 bg-white border border-gray-200 text-gray-700 font-medium py-3 rounded-xl hover:bg-gray-50 transition text-sm"
          >
            {copied ? "✅ Copied!" : "📋 Copy Link"}
          </button>
          <a
            href={getWhatsAppShareLink(
              hangout.title,
              hangout.share_code,
              hangout.price_per_person
            )}
            target="_blank"
            rel="noopener noreferrer"
            className="flex-1 bg-green-600 text-white font-medium py-3 rounded-xl hover:bg-green-700 transition text-sm text-center"
          >
            💬 WhatsApp
          </a>
        </div>
        <p className="text-xs text-gray-500 mt-2 text-center">
          Share code: <span className="font-mono font-bold">{hangout.share_code}</span>
        </p>
      </div>

      {/* Who&apos;s In */}
      <div>
        <h3 className="font-bold text-gray-900 mb-3">Who&apos;s in?</h3>
        {rsvps.length === 0 ? (
          <p className="text-gray-400 text-sm">
            No one yet. Be the first to commit!
          </p>
        ) : (
          <div className="space-y-2">
            {rsvps.map((rsvp) => (
              <div
                key={rsvp.id}
                className="flex items-center justify-between bg-white rounded-xl border border-gray-100 p-3"
              >
                <div className="flex items-center gap-3">
                  <div className="w-8 h-8 rounded-full bg-orange-100 flex items-center justify-center text-sm font-medium text-orange-700">
                    {rsvp.user?.name?.charAt(0)?.toUpperCase() || "?"}
                  </div>
                  <span className="font-medium text-gray-900">
                    {rsvp.user?.name || "Anonymous"}
                  </span>
                </div>
                <span
                  className={`text-xs font-medium px-2 py-1 rounded-full ${
                    rsvp.status === "paid"
                      ? "bg-green-100 text-green-700"
                      : rsvp.status === "pending"
                      ? "bg-yellow-100 text-yellow-700"
                      : "bg-gray-100 text-gray-500"
                  }`}
                >
                  {rsvp.status === "paid" ? "✅ Paid" : "⏳ Pending"}
                </span>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* RSVP / Pay Button */}
      {!userHasRSVPd ? (
        <button
          onClick={handleRSVP}
          disabled={rsvpMutation.isPending}
          className="w-full bg-orange-600 text-white font-bold text-lg py-4 rounded-xl hover:bg-orange-700 transition disabled:opacity-50"
        >
          {rsvpMutation.isPending
            ? "Joining..."
            : hangout.price_per_person > 0
            ? `I'm In! 🙋 (${formatPrice(hangout.price_per_person)})`
            : "I'm In! 🙋"}
        </button>
      ) : needsPayment ? (
        <div className="space-y-3">
          <div className="text-center bg-yellow-50 text-yellow-700 font-medium py-3 rounded-xl">
            ⏳ RSVP&apos;d — payment pending
          </div>
          {showPayModal ? (
            <div className="bg-white border border-gray-200 rounded-xl p-4 space-y-3">
              <label className="block text-sm font-medium text-gray-700">
                M-Pesa phone number
              </label>
              <input
                type="tel"
                value={payPhone}
                onChange={(e) => setPayPhone(e.target.value)}
                placeholder="0712 345 678"
                className="w-full px-4 py-3 rounded-xl border border-gray-200 focus:outline-none focus:ring-2 focus:ring-green-500 focus:border-transparent"
              />
              <button
                onClick={handlePay}
                disabled={payMutation.isPending || !payPhone}
                className="w-full bg-green-600 text-white font-bold py-3 rounded-xl hover:bg-green-700 transition disabled:opacity-50"
              >
                {payMutation.isPending
                  ? "Sending prompt..."
                  : `Pay ${formatPrice(hangout.price_per_person)} via M-Pesa 📱`}
              </button>
            </div>
          ) : (
            <button
              onClick={() => setShowPayModal(true)}
              className="w-full bg-green-600 text-white font-bold text-lg py-4 rounded-xl hover:bg-green-700 transition"
            >
              Pay {formatPrice(hangout.price_per_person)} via M-Pesa 💳
            </button>
          )}
        </div>
      ) : (
        <div className="text-center bg-green-50 text-green-700 font-medium py-4 rounded-xl">
          {userRSVP?.status === "paid"
            ? "✅ Paid & confirmed! See you there."
            : "✅ You're in! See you there."}
        </div>
      )}
    </div>
  );
}
