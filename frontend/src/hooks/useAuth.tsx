import React, { createContext, useCallback, useContext, useEffect, useState } from 'react';
import { apiRequest, clearCsrfToken } from '../services/api';
import { User } from '../types';

interface AuthState {
  user: User | null;
  displayName: string;
  loading: boolean;
  refresh: () => Promise<void>;
  logout: () => Promise<void>;
  logoutAll: () => Promise<void>;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [displayName, setDisplayName] = useState('');
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    try {
      const data = await apiRequest<{ user: User; display_name: string }>('/auth/me');
      setUser(data.user);
      setDisplayName(data.display_name || data.user.email);
    } catch {
      setUser(null);
      setDisplayName('');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh();
  }, [refresh]);

  useEffect(() => {
    const onStorage = (e: StorageEvent) => {
      if (e.key === 'tylo_auth_sync') {
        refresh();
      }
    };
    window.addEventListener('storage', onStorage);
    return () => window.removeEventListener('storage', onStorage);
  }, [refresh]);

  const notifyTabs = () => {
    try {
      window.localStorage.setItem('tylo_auth_sync', String(Date.now()));
    } catch {
      // Ignore storage errors in private browsing modes
    }
  };

  const logout = useCallback(async () => {
    await apiRequest('/auth/logout', { method: 'POST' }).catch(() => {});
    clearCsrfToken();
    setUser(null);
    setDisplayName('');
    notifyTabs();
  }, []);

  const logoutAll = useCallback(async () => {
    await apiRequest('/auth/logout-all', { method: 'POST' }).catch(() => {});
    clearCsrfToken();
    setUser(null);
    setDisplayName('');
    notifyTabs();
  }, []);

  return (
    <AuthContext.Provider value={{ user, displayName, loading, refresh, logout, logoutAll }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider');
  return ctx;
}
