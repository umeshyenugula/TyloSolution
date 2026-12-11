import React, { useEffect, useState } from 'react';
import { Navigate, NavLink, Outlet, useNavigate } from 'react-router-dom';
import {
  Award, BookOpen, CheckSquare, ClipboardList, CreditCard, FileText,
  FolderKanban, GraduationCap, LayoutDashboard, LogOut, Menu, Moon, Settings,
  ShieldAlert, Sun, Users, BarChart3, Globe, Scale, ScrollText, RefreshCw, X,
} from 'lucide-react';
import { BrandLogo, LoadingPanel } from '../components/UI';
import { useAuth } from '../hooks/useAuth';
import { useTheme } from '../hooks/useTheme';
import { Role } from '../types';

interface NavItem {
  label: string;
  to: string;
  icon: React.ReactNode;
  end?: boolean;
}

function IsolatedPortalLayout({
  allowedRole,
  loginPath,
  portalLabel,
  navItems,
}: {
  allowedRole: Role;
  loginPath: string;
  portalLabel: string;
  navItems: NavItem[];
}) {
  const { user, displayName, loading, logout } = useAuth();
  const { dark, toggle } = useTheme();
  const navigate = useNavigate();
  const [mobileNavOpen, setMobileNavOpen] = useState(false);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setMobileNavOpen(false);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, []);

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-neutral-bg dark:bg-charcoal">
        <LoadingPanel label={`Verifying ${portalLabel} session...`} />
      </div>
    );
  }

  if (!user || user.role !== allowedRole) {
    return <Navigate to={loginPath} replace />;
  }

  const sidebarContent = (onNavigate?: () => void) => (
    <>
      <div className="border-b border-black/10 p-5 dark:border-white/10">
        <BrandLogo />
        <div className="mt-4 border-l-2 border-[#0009F2] pl-3">
          <p className="font-mono text-[10px] font-medium uppercase tracking-[0.14em] text-[#0009F2] dark:text-[#9AA1FF]">{portalLabel}</p>
          <p className="mt-0.5 truncate text-xs text-black/65 dark:text-white/65">{displayName}</p>
        </div>
      </div>
      <nav className="flex-1 overflow-y-auto p-3 space-y-1">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.end}
            onClick={onNavigate}
            className={({ isActive }) =>
              `flex items-center gap-3 rounded-[6px] px-3.5 py-2.5 text-sm font-medium transition-all ${
                isActive
                  ? 'bg-[#0009F2] text-white'
                  : 'text-black/75 hover:bg-[#EEECE9] hover:text-[#0009F2] dark:text-white/75 dark:hover:bg-white/5 dark:hover:text-[#9AA1FF]'
              }`
            }
          >
            {item.icon}
            <span>{item.label}</span>
          </NavLink>
        ))}
      </nav>
      <div className="border-t border-black/10 p-3 space-y-2 dark:border-white/10">
        <button
          type="button"
          onClick={toggle}
          className="flex w-full items-center gap-2 rounded-[5px] border border-black/15 px-3 py-2 font-mono text-[11px] font-medium uppercase tracking-wider hover:border-[#0009F2] hover:text-[#0009F2] dark:border-white/15"
        >
          {dark ? <Sun className="h-3.5 w-3.5" /> : <Moon className="h-3.5 w-3.5" />}
          {dark ? 'Light Theme' : 'Dark Theme'}
        </button>
        <button
          type="button"
          onClick={async () => {
            await logout();
            navigate(loginPath);
          }}
          className="flex w-full items-center gap-2 rounded-[5px] border border-red-700/25 px-3 py-2 font-mono text-[11px] font-medium uppercase tracking-wider text-red-700 hover:bg-red-700/10 dark:text-red-300"
        >
          <LogOut className="h-3.5 w-3.5" />
          Sign Out
        </button>
      </div>
    </>
  );

  return (
    <div className="min-h-screen flex bg-[#EEECE9] text-black dark:bg-[#0A0A0A] dark:text-[#F5F4F0]">
      <aside className="hidden w-64 shrink-0 flex-col border-r border-black/10 bg-white dark:border-white/10 dark:bg-[#141414] md:flex">
        {sidebarContent()}
      </aside>

      {/* Mobile Hamburger Drawer */}
      {mobileNavOpen && (
        <div className="fixed inset-0 z-50 md:hidden" role="dialog" aria-modal="true" aria-label="Portal Navigation">
          <div className="fixed inset-0 bg-black/60 backdrop-blur-sm" onClick={() => setMobileNavOpen(false)} />
          <aside className="fixed inset-y-0 left-0 flex w-72 max-w-[85vw] flex-col border-r border-black/10 bg-white shadow-2xl dark:border-white/10 dark:bg-[#141414]">
            <div className="flex justify-end px-4 pt-3">
              <button
                type="button"
                onClick={() => setMobileNavOpen(false)}
                className="rounded-[5px] border border-black/15 p-2 dark:border-white/15"
                aria-label="Close portal menu"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            {sidebarContent(() => setMobileNavOpen(false))}
          </aside>
        </div>
      )}

      <div className="flex flex-1 flex-col min-w-0">
        <header className="flex items-center justify-between gap-3 border-b border-black/10 bg-white/90 px-4 py-3.5 backdrop-blur-md dark:border-white/10 dark:bg-[#141414]/90 sm:px-6 lg:px-8">
          <div className="flex items-center gap-3 min-w-0">
            <button
              type="button"
              onClick={() => setMobileNavOpen(true)}
              className="rounded-[5px] border border-black/20 p-2 md:hidden dark:border-white/20"
              aria-label="Open portal navigation"
            >
              <Menu className="h-4 w-4" />
            </button>
            <div className="min-w-0">
              <p className="font-mono text-[11px] font-medium uppercase tracking-[0.14em] text-[#0009F2] dark:text-[#9AA1FF] truncate">{portalLabel}</p>
              <p className="text-xs text-black/55 dark:text-white/55 truncate">Signed in as {user.email}</p>
            </div>
          </div>
          <div className="flex items-center gap-2 md:hidden shrink-0">
            <button type="button" onClick={toggle} className="rounded-[5px] border border-black/20 p-2 dark:border-white/20" aria-label="Toggle theme">
              {dark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </button>
          </div>
        </header>

        <main className="flex-1 p-4 sm:p-6 lg:p-10">
          <Outlet />
        </main>
      </div>
    </div>
  );
}

export function StudentLayout() {
  return (
    <IsolatedPortalLayout
      allowedRole="STUDENT"
      loginPath="/student/login"
      portalLabel="Student Portal"
      navItems={[
        { label: 'Overview', to: '/student/dashboard', icon: <LayoutDashboard className="h-4 w-4" />, end: true },
        { label: 'My Profile', to: '/student/dashboard/profile', icon: <Users className="h-4 w-4" /> },
        { label: 'Explore Internships', to: '/student/dashboard/explore', icon: <GraduationCap className="h-4 w-4" /> },
        { label: 'My Applications', to: '/student/dashboard/applications', icon: <ClipboardList className="h-4 w-4" /> },
        { label: 'My Internships', to: '/student/dashboard/internships', icon: <FolderKanban className="h-4 w-4" /> },
        { label: 'Learning Modules', to: '/student/dashboard/modules', icon: <BookOpen className="h-4 w-4" /> },
        { label: 'Assignments', to: '/student/dashboard/assignments', icon: <FileText className="h-4 w-4" /> },
        { label: 'Performance', to: '/student/dashboard/performance', icon: <BarChart3 className="h-4 w-4" /> },
        { label: 'Certificates', to: '/student/dashboard/certificates', icon: <Award className="h-4 w-4" /> },
        { label: 'Payments', to: '/student/dashboard/payments', icon: <CreditCard className="h-4 w-4" /> },
        { label: 'Settings', to: '/student/dashboard/settings', icon: <Settings className="h-4 w-4" /> },
      ]}
    />
  );
}

export function EvaluatorLayout() {
  return (
    <IsolatedPortalLayout
      allowedRole="EVALUATOR"
      loginPath="/officer/login"
      portalLabel="Evaluator Portal"
      navItems={[
        { label: 'Overview', to: '/evaluator/dashboard', icon: <LayoutDashboard className="h-4 w-4" />, end: true },
        { label: 'Assigned Tracks', to: '/evaluator/dashboard/tracks', icon: <FolderKanban className="h-4 w-4" /> },
        { label: 'Students', to: '/evaluator/dashboard/students', icon: <Users className="h-4 w-4" /> },
        { label: 'Assignments', to: '/evaluator/dashboard/assignments', icon: <FileText className="h-4 w-4" /> },
        { label: 'Evaluations', to: '/evaluator/dashboard/evaluations', icon: <CheckSquare className="h-4 w-4" /> },
        { label: 'Course Content', to: '/evaluator/dashboard/content', icon: <BookOpen className="h-4 w-4" /> },
        { label: 'Analytics', to: '/evaluator/dashboard/analytics', icon: <BarChart3 className="h-4 w-4" /> },
        { label: 'Profile', to: '/evaluator/dashboard/profile', icon: <Settings className="h-4 w-4" /> },
      ]}
    />
  );
}

export function AdminLayout() {
  return (
    <IsolatedPortalLayout
      allowedRole="ADMIN"
      loginPath="/admin/login"
      portalLabel="Administration Console"
      navItems={[
        { label: 'Overview', to: '/admin', icon: <LayoutDashboard className="h-4 w-4" />, end: true },
        { label: 'Internship Tracks', to: '/admin/tracks', icon: <GraduationCap className="h-4 w-4" /> },
        { label: 'Modules', to: '/admin/modules', icon: <BookOpen className="h-4 w-4" /> },
        { label: 'Assignments', to: '/admin/assignments', icon: <FileText className="h-4 w-4" /> },
        { label: 'Students', to: '/admin/students', icon: <Users className="h-4 w-4" /> },
        { label: 'Applications', to: '/admin/applications', icon: <ClipboardList className="h-4 w-4" /> },
        { label: 'Evaluators', to: '/admin/evaluators', icon: <CheckSquare className="h-4 w-4" /> },
        { label: 'Payments', to: '/admin/payments', icon: <CreditCard className="h-4 w-4" /> },
        { label: 'Refunds', to: '/admin/refunds', icon: <RefreshCw className="h-4 w-4" /> },
        { label: 'Certificates', to: '/admin/certificates', icon: <Award className="h-4 w-4" /> },
        { label: 'Analytics', to: '/admin/analytics', icon: <BarChart3 className="h-4 w-4" /> },
        { label: 'Website Content', to: '/admin/content', icon: <Globe className="h-4 w-4" /> },
        { label: 'Legal Policies', to: '/admin/policies', icon: <Scale className="h-4 w-4" /> },
        { label: 'Audit Logs', to: '/admin/audit-logs', icon: <ScrollText className="h-4 w-4" /> },
        { label: 'Settings', to: '/admin/settings', icon: <ShieldAlert className="h-4 w-4" /> },
      ]}
    />
  );
}
