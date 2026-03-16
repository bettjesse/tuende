import "../globals.css";
import { AuthProvider } from "@/lib/auth";
import { QueryProvider } from "@/lib/query-provider";
import Navbar from "@/components/Navbar";

export default function AppLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <QueryProvider>
      <AuthProvider>
        <Navbar />
        <main className="max-w-5xl mx-auto px-4 py-6">{children}</main>
      </AuthProvider>
    </QueryProvider>
  );
}
