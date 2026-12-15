import { lazy, Suspense } from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { AuthProvider } from './hooks/useAuth';
import { ThemeProvider } from './hooks/useTheme';
import { AdminLayout, EvaluatorLayout, StudentLayout } from './layouts/DashboardLayouts';
import { PublicLayout } from './layouts/PublicLayout';
import { LoadingPanel } from './components/UI';

const ForgotPasswordPage = lazy(() => import('./pages/public/AuthPages').then((m) => ({ default: m.ForgotPasswordPage })));
const LoginPage = lazy(() => import('./pages/public/AuthPages').then((m) => ({ default: m.LoginPage })));
const ResetPasswordPage = lazy(() => import('./pages/public/AuthPages').then((m) => ({ default: m.ResetPasswordPage })));
const StudentRegisterPage = lazy(() => import('./pages/public/AuthPages').then((m) => ({ default: m.StudentRegisterPage })));
const VerifyEmailPage = lazy(() => import('./pages/public/AuthPages').then((m) => ({ default: m.VerifyEmailPage })));
const HomePage = lazy(() => import('./pages/public/HomePage').then((m) => ({ default: m.HomePage })));
const InternshipDetailPage = lazy(() => import('./pages/public/InternshipDetailPage').then((m) => ({ default: m.InternshipDetailPage })));
const InternshipsPage = lazy(() => import('./pages/public/InternshipsPage').then((m) => ({ default: m.InternshipsPage })));
const LegalPage = lazy(() => import('./pages/public/LegalPage').then((m) => ({ default: m.LegalPage })));
const VerifyCertificatePage = lazy(() => import('./pages/public/VerifyCertificatePage').then((m) => ({ default: m.VerifyCertificatePage })));
const StudentApplicationsPage = lazy(() => import('./pages/student/StudentPages').then((m) => ({ default: m.StudentApplicationsPage })));
const StudentExplorePage = lazy(() => import('./pages/student/StudentPages').then((m) => ({ default: m.StudentExplorePage })));
const StudentOverviewPage = lazy(() => import('./pages/student/StudentPages').then((m) => ({ default: m.StudentOverviewPage })));
const StudentProfilePage = lazy(() => import('./pages/student/StudentPages').then((m) => ({ default: m.StudentProfilePage })));
const StudentAssignmentsPage = lazy(() => import('./pages/student/StudentPortalDetail').then((m) => ({ default: m.StudentAssignmentsPage })));
const StudentCertificatesPage = lazy(() => import('./pages/student/StudentPortalDetail').then((m) => ({ default: m.StudentCertificatesPage })));
const StudentInternshipsPage = lazy(() => import('./pages/student/StudentPortalDetail').then((m) => ({ default: m.StudentInternshipsPage })));
const StudentModulesPage = lazy(() => import('./pages/student/StudentPortalDetail').then((m) => ({ default: m.StudentModulesPage })));
const StudentPaymentsPage = lazy(() => import('./pages/student/StudentPortalDetail').then((m) => ({ default: m.StudentPaymentsPage })));
const StudentPerformancePage = lazy(() => import('./pages/student/StudentPortalDetail').then((m) => ({ default: m.StudentPerformancePage })));
const StudentSettingsPage = lazy(() => import('./pages/student/StudentPortalDetail').then((m) => ({ default: m.StudentSettingsPage })));
const EvaluatorAnalyticsPage = lazy(() => import('./pages/evaluator/EvaluatorPages').then((m) => ({ default: m.EvaluatorAnalyticsPage })));
const EvaluatorAssignmentsPage = lazy(() => import('./pages/evaluator/EvaluatorPages').then((m) => ({ default: m.EvaluatorAssignmentsPage })));
const EvaluatorContentPage = lazy(() => import('./pages/evaluator/EvaluatorPages').then((m) => ({ default: m.EvaluatorContentPage })));
const EvaluatorEvaluationsPage = lazy(() => import('./pages/evaluator/EvaluatorPages').then((m) => ({ default: m.EvaluatorEvaluationsPage })));
const EvaluatorOverviewPage = lazy(() => import('./pages/evaluator/EvaluatorPages').then((m) => ({ default: m.EvaluatorOverviewPage })));
const EvaluatorProfilePage = lazy(() => import('./pages/evaluator/EvaluatorPages').then((m) => ({ default: m.EvaluatorProfilePage })));
const EvaluatorStudentsPage = lazy(() => import('./pages/evaluator/EvaluatorPages').then((m) => ({ default: m.EvaluatorStudentsPage })));
const EvaluatorTracksPage = lazy(() => import('./pages/evaluator/EvaluatorPages').then((m) => ({ default: m.EvaluatorTracksPage })));
const AdminApplicationsPage = lazy(() => import('./pages/admin/AdminPages').then((m) => ({ default: m.AdminApplicationsPage })));
const AdminAssignmentsPage = lazy(() => import('./pages/admin/AdminPages').then((m) => ({ default: m.AdminAssignmentsPage })));
const AdminEvaluatorsPage = lazy(() => import('./pages/admin/AdminPages').then((m) => ({ default: m.AdminEvaluatorsPage })));
const AdminModulesPage = lazy(() => import('./pages/admin/AdminPages').then((m) => ({ default: m.AdminModulesPage })));
const AdminOverviewPage = lazy(() => import('./pages/admin/AdminPages').then((m) => ({ default: m.AdminOverviewPage })));
const AdminTracksPage = lazy(() => import('./pages/admin/AdminPages').then((m) => ({ default: m.AdminTracksPage })));
const AdminAuditLogsPage = lazy(() => import('./pages/admin/AdminOpsPages').then((m) => ({ default: m.AdminAuditLogsPage })));
const AdminCertificatesPage = lazy(() => import('./pages/admin/AdminOpsPages').then((m) => ({ default: m.AdminCertificatesPage })));
const AdminContentPage = lazy(() => import('./pages/admin/AdminOpsPages').then((m) => ({ default: m.AdminContentPage })));
const AdminPaymentsPage = lazy(() => import('./pages/admin/AdminOpsPages').then((m) => ({ default: m.AdminPaymentsPage })));
const AdminPoliciesPage = lazy(() => import('./pages/admin/AdminOpsPages').then((m) => ({ default: m.AdminPoliciesPage })));
const AdminRefundsPage = lazy(() => import('./pages/admin/AdminOpsPages').then((m) => ({ default: m.AdminRefundsPage })));
const AdminSettingsPage = lazy(() => import('./pages/admin/AdminOpsPages').then((m) => ({ default: m.AdminSettingsPage })));
const AdminStudentsPage = lazy(() => import('./pages/admin/AdminOpsPages').then((m) => ({ default: m.AdminStudentsPage })));

export function App() {
  return (
    <ThemeProvider>
      <AuthProvider>
        <BrowserRouter>
          <Suspense
            fallback={
              <div className="mx-auto max-w-md px-4 py-20" role="status" aria-live="polite">
                <LoadingPanel label="Loading workspace..." />
              </div>
            }
          >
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
          </Suspense>
        </BrowserRouter>
      </AuthProvider>
    </ThemeProvider>
  );
}

export default App;
