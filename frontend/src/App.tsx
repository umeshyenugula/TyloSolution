import React from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { AuthProvider } from './hooks/useAuth';
import { ThemeProvider } from './hooks/useTheme';
import { AdminLayout, EvaluatorLayout, StudentLayout } from './layouts/DashboardLayouts';
import { PublicLayout } from './layouts/PublicLayout';
import {
  ForgotPasswordPage, LoginPage, ResetPasswordPage, StudentRegisterPage, VerifyEmailPage,
} from './pages/public/AuthPages';
import { HomePage } from './pages/public/HomePage';
import { InternshipDetailPage } from './pages/public/InternshipDetailPage';
import { InternshipsPage } from './pages/public/InternshipsPage';
import { LegalPage } from './pages/public/LegalPage';
import { VerifyCertificatePage } from './pages/public/VerifyCertificatePage';
import {
  StudentApplicationsPage, StudentExplorePage, StudentOverviewPage, StudentProfilePage,
} from './pages/student/StudentPages';
import {
  StudentAssignmentsPage, StudentCertificatesPage, StudentInternshipsPage,
  StudentModulesPage, StudentPaymentsPage, StudentPerformancePage, StudentSettingsPage,
} from './pages/student/StudentPortalDetail';
import {
  EvaluatorAnalyticsPage, EvaluatorAssignmentsPage, EvaluatorContentPage,
  EvaluatorEvaluationsPage, EvaluatorOverviewPage, EvaluatorProfilePage,
  EvaluatorStudentsPage, EvaluatorTracksPage,
} from './pages/evaluator/EvaluatorPages';
import {
  AdminApplicationsPage, AdminAssignmentsPage, AdminEvaluatorsPage,
  AdminModulesPage, AdminOverviewPage, AdminTracksPage,
} from './pages/admin/AdminPages';
import {
  AdminAuditLogsPage, AdminCertificatesPage, AdminContentPage,
  AdminPaymentsPage, AdminPoliciesPage, AdminRefundsPage,
  AdminSettingsPage, AdminStudentsPage,
} from './pages/admin/AdminOpsPages';

export function App() {
  return (
    <ThemeProvider>
      <AuthProvider>
        <BrowserRouter>
          <Routes>
            {/* Public Organizational Website */}
            <Route element={<PublicLayout />}>
              <Route path="/" element={<HomePage />} />
              <Route path="/internships" element={<InternshipsPage />} />
              <Route path="/internships/:slug" element={<InternshipDetailPage />} />
              <Route path="/verify" element={<VerifyCertificatePage />} />
              <Route path="/verify/:cid" element={<VerifyCertificatePage />} />
              <Route path="/privacy-policy" element={<LegalPage policyType="PRIVACY_POLICY" />} />
              <Route path="/terms" element={<LegalPage policyType="TERMS" />} />
              <Route path="/refund-policy" element={<LegalPage policyType="REFUND_POLICY" />} />
              <Route path="/data-protection" element={<LegalPage policyType="DATA_PROTECTION" />} />
              <Route path="/student/login" element={<LoginPage portal="STUDENT" />} />
              <Route path="/student/register" element={<StudentRegisterPage />} />
              <Route path="/verify-email" element={<VerifyEmailPage />} />
              <Route path="/forgot-password" element={<ForgotPasswordPage />} />
              <Route path="/reset-password" element={<ResetPasswordPage mode="reset" />} />
              <Route path="/officer/login" element={<LoginPage portal="EVALUATOR" />} />
              <Route path="/officer/activate" element={<ResetPasswordPage mode="invite" />} />
              {/* Hidden private admin login route (never linked in public navigation) */}
              <Route path="/admin/login" element={<LoginPage portal="ADMIN" />} />
            </Route>

            {/* Isolated Student Portal */}
            <Route path="/student/dashboard" element={<StudentLayout />}>
              <Route index element={<StudentOverviewPage />} />
              <Route path="profile" element={<StudentProfilePage />} />
              <Route path="explore" element={<StudentExplorePage />} />
              <Route path="applications" element={<StudentApplicationsPage />} />
              <Route path="internships" element={<StudentInternshipsPage />} />
              <Route path="modules" element={<StudentModulesPage />} />
              <Route path="assignments" element={<StudentAssignmentsPage />} />
              <Route path="performance" element={<StudentPerformancePage />} />
              <Route path="certificates" element={<StudentCertificatesPage />} />
              <Route path="payments" element={<StudentPaymentsPage />} />
              <Route path="settings" element={<StudentSettingsPage />} />
            </Route>

            {/* Isolated Evaluator Portal */}
            <Route path="/evaluator/dashboard" element={<EvaluatorLayout />}>
              <Route index element={<EvaluatorOverviewPage />} />
              <Route path="tracks" element={<EvaluatorTracksPage />} />
              <Route path="students" element={<EvaluatorStudentsPage />} />
              <Route path="assignments" element={<EvaluatorAssignmentsPage />} />
              <Route path="evaluations" element={<EvaluatorEvaluationsPage />} />
              <Route path="content" element={<EvaluatorContentPage />} />
              <Route path="analytics" element={<EvaluatorAnalyticsPage />} />
              <Route path="profile" element={<EvaluatorProfilePage />} />
            </Route>

            {/* Isolated Admin Portal */}
            <Route path="/admin" element={<AdminLayout />}>
              <Route index element={<AdminOverviewPage />} />
              <Route path="tracks" element={<AdminTracksPage />} />
              <Route path="modules" element={<AdminModulesPage />} />
              <Route path="assignments" element={<AdminAssignmentsPage />} />
              <Route path="students" element={<AdminStudentsPage />} />
              <Route path="applications" element={<AdminApplicationsPage />} />
              <Route path="evaluators" element={<AdminEvaluatorsPage />} />
              <Route path="payments" element={<AdminPaymentsPage />} />
              <Route path="refunds" element={<AdminRefundsPage />} />
              <Route path="certificates" element={<AdminCertificatesPage />} />
              <Route path="analytics" element={<AdminOverviewPage />} />
              <Route path="content" element={<AdminContentPage />} />
              <Route path="policies" element={<AdminPoliciesPage />} />
              <Route path="audit-logs" element={<AdminAuditLogsPage />} />
              <Route path="settings" element={<AdminSettingsPage />} />
            </Route>

            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </BrowserRouter>
      </AuthProvider>
    </ThemeProvider>
  );
}

export default App;
