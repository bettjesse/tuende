import type { Metadata } from "next";
import "../globals.css";
import { AuthProvider } from "@/lib/auth";
import { QueryProvider } from "@/lib/query-provider";

export const metadata: Metadata = {
  title: "Tuende - Weekend Plans, Sorted",
  description:
    "Discover weekend events in Nairobi, create group plans, and pay via M-Pesa. No more ghosting!",
};

export default function LandingLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <QueryProvider>
      <AuthProvider>{children}</AuthProvider>
    </QueryProvider>
  );
}
