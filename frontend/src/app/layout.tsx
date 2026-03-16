import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Tuende - Weekend Plans, Sorted",
  description:
    "Discover weekend events in Nairobi, create group plans, and pay via M-Pesa. No more ghosting!",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className="antialiased">{children}</body>
    </html>
  );
}
