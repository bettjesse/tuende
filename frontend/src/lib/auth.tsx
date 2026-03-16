"use client";

import {
  createContext,
  useContext,
  useEffect,
  useState,
  ReactNode,
} from "react";
import { api } from "@/lib/api";
import { User } from "@/lib/types";

interface AuthContextType {
  user: User | null;
  token: string | null;
  isLoading: boolean;
  login: (phone: string) => Promise<void>;
  register: (phone: string, name: string) => Promise<void>;
  logout: () => void;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [token, setToken] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  // On mount, check for saved token
  useEffect(() => {
    const savedToken = localStorage.getItem("tuende_token");
    if (savedToken) {
      api.setToken(savedToken);
      setToken(savedToken);
      api
        .getMe()
        .then((user) => {
          setUser(user);
        })
        .catch(() => {
          // Token expired or invalid
          localStorage.removeItem("tuende_token");
          api.setToken(null);
        })
        .finally(() => setIsLoading(false));
    } else {
      setIsLoading(false);
    }
  }, []);

  const login = async (phone: string) => {
    const resp = await api.login(phone);
    localStorage.setItem("tuende_token", resp.token);
    api.setToken(resp.token);
    setToken(resp.token);
    setUser(resp.user);
  };

  const register = async (phone: string, name: string) => {
    const resp = await api.register(phone, name);
    localStorage.setItem("tuende_token", resp.token);
    api.setToken(resp.token);
    setToken(resp.token);
    setUser(resp.user);
  };

  const logout = () => {
    localStorage.removeItem("tuende_token");
    api.setToken(null);
    setToken(null);
    setUser(null);
  };

  return (
    <AuthContext.Provider
      value={{ user, token, isLoading, login, register, logout }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return context;
}
