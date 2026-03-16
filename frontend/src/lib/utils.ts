import { Category } from "./types";

export function formatPrice(price: number): string {
  return `KES ${price.toLocaleString()}`;
}

export function formatDate(dateStr: string): string {
  const date = new Date(dateStr);
  return date.toLocaleDateString("en-KE", {
    weekday: "short",
    month: "short",
    day: "numeric",
  });
}

export function formatTime(time: string): string {
  if (!time) return "";
  const [hours, minutes] = time.split(":");
  const h = parseInt(hours);
  const ampm = h >= 12 ? "PM" : "AM";
  const h12 = h % 12 || 12;
  return `${h12}:${minutes} ${ampm}`;
}

export function getCategoryLabel(category: Category): string {
  const labels: Record<Category, string> = {
    food_drink: "🍷 Food & Drink",
    outdoors: "🌿 Outdoors",
    nightlife: "🎶 Nightlife",
    sports: "⚽ Sports",
    arts: "🎨 Arts",
    other: "✨ Other",
  };
  return labels[category] || category;
}

export function getCategoryEmoji(category: Category): string {
  const emojis: Record<Category, string> = {
    food_drink: "🍷",
    outdoors: "🌿",
    nightlife: "🎶",
    sports: "⚽",
    arts: "🎨",
    other: "✨",
  };
  return emojis[category] || "✨";
}

export function getShareUrl(shareCode: string): string {
  const base =
    process.env.NEXT_PUBLIC_APP_URL || "http://localhost:3000";
  return `${base}/join/${shareCode}`;
}

export function getWhatsAppShareLink(
  title: string,
  shareCode: string,
  price: number
): string {
  const url = getShareUrl(shareCode);
  const text = `Tuende! 🎉\n\n${title}\n💰 ${formatPrice(price)} per person\n\nJoin here: ${url}`;
  return `https://wa.me/?text=${encodeURIComponent(text)}`;
}
